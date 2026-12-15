package httpx

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/auth"
	"paylix/server/internal/store"
)

// seedTransaction inserts one transaction with known values, so the metric
// aggregates can be asserted exactly.
func seedTransaction(t *testing.T, srv *Server, merchantID, state string, amountPaisa int64) {
	t.Helper()
	seedTransactionAt(t, srv, merchantID, "SEED"+uuid.NewString()[:8], "ref", state, amountPaisa, time.Now())
}

// seedTransactionAt inserts one transaction with exact values, so paging, search
// and the date filter can be asserted precisely.
func seedTransactionAt(t *testing.T, srv *Server, merchantID, trx, reference, state string, amountPaisa int64, occurredAt time.Time) {
	t.Helper()
	if _, err := srv.store.Pool().Exec(context.Background(),
		`INSERT INTO transactions
		   (merchant_id, provider, trx_id, amount_paisa, sender_number, reference, occurred_at, state)
		 VALUES ($1, 'bkash', $2, $3, '01700000000', $5, $6, $4)`,
		merchantID, trx, amountPaisa, state, reference, occurredAt); err != nil {
		t.Fatal(err)
	}
}

func decodeInto(t *testing.T, recorderBody []byte, destination any) {
	t.Helper()
	if err := json.Unmarshal(recorderBody, destination); err != nil {
		t.Fatalf("decode %s: %v", recorderBody, err)
	}
}

// The metrics endpoint must return real aggregates for the window, not invented
// numbers, and days with no activity must still appear.
func TestDashboardMetricsReflectRealPayments(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, cookies)

	seedTransaction(t, srv, merchantID, store.StateVerified, 125000)
	seedTransaction(t, srv, merchantID, store.StateVerified, 75000)
	seedTransaction(t, srv, merchantID, store.StateRejected, 50000)

	recorder := doJSON(t, srv, "GET", "/v1/dashboard/metrics?range=7d", nil, requestOptions{cookies: cookies})
	if recorder.Code != http.StatusOK {
		t.Fatalf("metrics returned %d %s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		Metrics struct {
			From                 time.Time `json:"from"`
			To                   time.Time `json:"to"`
			VerifiedPayments     int64     `json:"verified_payments"`
			VerifiedAmountPaisa  int64     `json:"verified_amount_paisa"`
			RejectedTransactions int64     `json:"rejected_transactions"`
			TotalTransactions    int64     `json:"total_transactions"`
			SuccessRate          float64   `json:"verification_success_rate"`
			Series               []struct {
				Day           string `json:"day"`
				VerifiedCount int64  `json:"verified_count"`
			} `json:"series"`
			ByProvider []struct {
				Key      string `json:"key"`
				Count    int64  `json:"count"`
				Verified int64  `json:"verified"`
			} `json:"by_provider"`
			ByState []struct {
				Key   string `json:"key"`
				Count int64  `json:"count"`
			} `json:"by_state"`
		} `json:"metrics"`
	}
	decodeInto(t, recorder.Body.Bytes(), &body)
	if body.Metrics.VerifiedPayments != 2 || body.Metrics.VerifiedAmountPaisa != 200000 {
		t.Fatalf("verified totals = %d / %d", body.Metrics.VerifiedPayments, body.Metrics.VerifiedAmountPaisa)
	}
	if body.Metrics.RejectedTransactions != 1 || body.Metrics.TotalTransactions != 3 {
		t.Fatalf("rejected/total = %d / %d", body.Metrics.RejectedTransactions, body.Metrics.TotalTransactions)
	}
	// 2 verified of 3 decided.
	if body.Metrics.SuccessRate < 0.66 || body.Metrics.SuccessRate > 0.67 {
		t.Fatalf("success rate = %v", body.Metrics.SuccessRate)
	}
	if len(body.Metrics.Series) != 7 {
		t.Fatalf("a 7 day window returned %d days", len(body.Metrics.Series))
	}
	today := time.Now().UTC().Format("2006-01-02")
	found := false
	for _, point := range body.Metrics.Series {
		if point.Day == today {
			found = true
			if point.VerifiedCount != 2 {
				t.Fatalf("today's verified count = %d", point.VerifiedCount)
			}
		}
	}
	if !found {
		t.Fatal("today is missing from the series")
	}
	if len(body.Metrics.ByProvider) != 1 || body.Metrics.ByProvider[0].Key != "bkash" ||
		body.Metrics.ByProvider[0].Verified != 2 {
		t.Fatalf("provider breakdown = %#v", body.Metrics.ByProvider)
	}
	if len(body.Metrics.ByState) != 2 {
		t.Fatalf("state breakdown = %#v", body.Metrics.ByState)
	}

	// A bad range is a clear 400 rather than a silent default.
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/metrics?range=eternity", nil, requestOptions{cookies: cookies}); recorder.Code != http.StatusBadRequest {
		t.Fatalf("an unknown range returned %d", recorder.Code)
	}
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/metrics?range=custom&from=nope", nil, requestOptions{cookies: cookies}); recorder.Code != http.StatusBadRequest {
		t.Fatalf("a malformed custom range returned %d", recorder.Code)
	}
}

// The whole team flow: invite, accept, sign in, and see the same merchant.
func TestTeamInviteAndAcceptFlow(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	ownerCSRF := csrfOf(ownerCookies)
	merchantID := ownerMerchantID(t, srv, ownerCookies)
	email := fmt.Sprintf("invited-%s@example.test", uuid.NewString())

	created := doJSON(t, srv, "POST", "/v1/team/invites",
		map[string]string{"email": email, "role": store.RoleOperator},
		requestOptions{cookies: ownerCookies, headers: map[string]string{"X-CSRF-Token": ownerCSRF}})
	if created.Code != http.StatusCreated {
		t.Fatalf("create invite returned %d %s", created.Code, created.Body.String())
	}
	var inviteBody struct {
		Code string `json:"code"`
	}
	decodeInto(t, created.Body.Bytes(), &inviteBody)
	if len(inviteBody.Code) != 8 {
		t.Fatalf("invitation code = %q", inviteBody.Code)
	}

	// Accepting is public: the code is the credential.
	accepted := doJSON(t, srv, "POST", "/v1/team/invites/accept",
		map[string]string{"code": inviteBody.Code, "password": "member-password-123"}, requestOptions{})
	if accepted.Code != http.StatusCreated {
		t.Fatalf("accept invite returned %d %s", accepted.Code, accepted.Body.String())
	}
	var acceptBody struct {
		Role string `json:"role"`
	}
	decodeInto(t, accepted.Body.Bytes(), &acceptBody)
	if acceptBody.Role != store.RoleOperator {
		t.Fatalf("accepted role = %q", acceptBody.Role)
	}
	memberCookies := accepted.Result().Cookies()

	// The code is spent.
	again := doJSON(t, srv, "POST", "/v1/team/invites/accept",
		map[string]string{"code": inviteBody.Code, "password": "another-password-123"}, requestOptions{})
	if again.Code != http.StatusUnauthorized {
		t.Fatalf("a spent invitation returned %d", again.Code)
	}

	// The new member sees the same merchant and can read the dashboard.
	me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: memberCookies})
	var meBody struct {
		Merchant struct {
			ID string `json:"id"`
		} `json:"merchant"`
		Role string `json:"role"`
	}
	decodeInto(t, me.Body.Bytes(), &meBody)
	if meBody.Merchant.ID != merchantID || meBody.Role != store.RoleOperator {
		t.Fatalf("member identity = %#v", meBody)
	}
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: memberCookies}); recorder.Code != http.StatusOK {
		t.Fatalf("the new member cannot read the dashboard: %d", recorder.Code)
	}

	// The roster shows the owner and the member.
	team := doJSON(t, srv, "GET", "/v1/team", nil, requestOptions{cookies: ownerCookies})
	var teamBody struct {
		Members []struct {
			Email string `json:"email"`
		} `json:"members"`
	}
	decodeInto(t, team.Body.Bytes(), &teamBody)
	if len(teamBody.Members) != 1 || teamBody.Members[0].Email != email {
		t.Fatalf("roster = %#v", teamBody.Members)
	}

	// A second invitation for the same email is refused.
	duplicate := doJSON(t, srv, "POST", "/v1/team/invites",
		map[string]string{"email": email, "role": store.RoleViewer},
		requestOptions{cookies: ownerCookies, headers: map[string]string{"X-CSRF-Token": ownerCSRF}})
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("inviting an existing member returned %d", duplicate.Code)
	}
}

// Changing the password must end every other session.
func TestPasswordChangeEndsOtherSessions(t *testing.T) {
	srv := newTestServer(t)
	first := registerMerchant(t, srv)
	email := ""
	{
		me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: first})
		var body struct {
			Merchant struct {
				Email string `json:"email"`
			} `json:"merchant"`
			CSRF string `json:"csrf_token"`
		}
		decodeInto(t, me.Body.Bytes(), &body)
		email = body.Merchant.Email
	}
	// A second session for the same account.
	secondRecorder := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": "a-perfectly-long-password"}, requestOptions{})
	if secondRecorder.Code != http.StatusOK {
		t.Fatalf("second sign-in returned %d", secondRecorder.Code)
	}
	second := secondRecorder.Result().Cookies()

	// A wrong current password is refused.
	wrong := doJSON(t, srv, "POST", "/v1/merchant/password",
		map[string]string{"current_password": "not-the-password", "new_password": "another-long-password"},
		requestOptions{cookies: first, headers: map[string]string{"X-CSRF-Token": csrfOf(first)}})
	if wrong.Code != http.StatusUnauthorized {
		t.Fatalf("a wrong current password returned %d", wrong.Code)
	}

	changed := doJSON(t, srv, "POST", "/v1/merchant/password",
		map[string]string{"current_password": "a-perfectly-long-password", "new_password": "another-long-password"},
		requestOptions{cookies: first, headers: map[string]string{"X-CSRF-Token": csrfOf(first)}})
	if changed.Code != http.StatusOK {
		t.Fatalf("password change returned %d %s", changed.Code, changed.Body.String())
	}
	var changedBody struct {
		SessionsRevoked int64 `json:"sessions_revoked"`
	}
	decodeInto(t, changed.Body.Bytes(), &changedBody)
	if changedBody.SessionsRevoked != 1 {
		t.Fatalf("revoked %d sessions, want 1", changedBody.SessionsRevoked)
	}
	// The session that changed the password still works; the other one does not.
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: first}); recorder.Code != http.StatusOK {
		t.Fatalf("the current session was ended: %d", recorder.Code)
	}
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: second}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("the other session survived a password change: %d", recorder.Code)
	}
	// The new password works and the old one does not.
	if recorder := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": "another-long-password"}, requestOptions{}); recorder.Code != http.StatusOK {
		t.Fatalf("the new password was refused: %d", recorder.Code)
	}
	if recorder := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": "a-perfectly-long-password"}, requestOptions{}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("the old password still works: %d", recorder.Code)
	}
}

// Two-factor enrolment through the API: setup, confirm with a real code, status,
// and the recovery codes handed over exactly once.
func TestTwoFactorEnrolmentThroughTheAPI(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	csrf := csrfOf(cookies)

	status := doJSON(t, srv, "GET", "/v1/merchant/2fa", nil, requestOptions{cookies: cookies})
	var statusBody struct {
		Enabled bool `json:"enabled"`
	}
	decodeInto(t, status.Body.Bytes(), &statusBody)
	if statusBody.Enabled {
		t.Fatal("two-factor is enabled on a fresh account")
	}

	setup := doJSON(t, srv, "POST", "/v1/merchant/2fa/setup", map[string]string{},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}})
	if setup.Code != http.StatusOK {
		t.Fatalf("setup returned %d %s", setup.Code, setup.Body.String())
	}
	var setupBody struct {
		Secret          string `json:"secret"`
		ProvisioningURI string `json:"provisioning_uri"`
	}
	decodeInto(t, setup.Body.Bytes(), &setupBody)
	if setupBody.Secret == "" || setupBody.ProvisioningURI == "" {
		t.Fatalf("setup response = %#v", setupBody)
	}

	secret, err := auth.DecodeTOTPSecret(setupBody.Secret)
	if err != nil {
		t.Fatal(err)
	}
	code := auth.TOTPCodeAt(secret, time.Now())
	confirm := doJSON(t, srv, "POST", "/v1/merchant/2fa/confirm",
		map[string]string{"code": code},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}})
	if confirm.Code != http.StatusOK {
		t.Fatalf("confirm returned %d %s", confirm.Code, confirm.Body.String())
	}
	var confirmBody struct {
		RecoveryCodes []string `json:"recovery_codes"`
	}
	decodeInto(t, confirm.Body.Bytes(), &confirmBody)
	if len(confirmBody.RecoveryCodes) != 10 {
		t.Fatalf("got %d recovery codes", len(confirmBody.RecoveryCodes))
	}

	after := doJSON(t, srv, "GET", "/v1/merchant/2fa", nil, requestOptions{cookies: cookies})
	var afterBody struct {
		Enabled                bool `json:"enabled"`
		RecoveryCodesRemaining int  `json:"recovery_codes_remaining"`
	}
	decodeInto(t, after.Body.Bytes(), &afterBody)
	if !afterBody.Enabled || afterBody.RecoveryCodesRemaining != 10 {
		t.Fatalf("status after confirm = %#v", afterBody)
	}

	// Disabling needs a live code, and a wrong one is refused.
	badDisable := doJSON(t, srv, "POST", "/v1/merchant/2fa/disable",
		map[string]string{"code": "000000"},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}})
	if badDisable.Code != http.StatusUnauthorized {
		t.Fatalf("a wrong code disabled two-factor: %d", badDisable.Code)
	}
	disabled := doJSON(t, srv, "POST", "/v1/merchant/2fa/disable",
		map[string]string{"code": auth.TOTPCodeAt(secret, time.Now())},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}})
	if disabled.Code != http.StatusOK {
		t.Fatalf("disable returned %d %s", disabled.Code, disabled.Body.String())
	}
}

// The webhook delivery log records a synthetic test event and can replay it.
func TestWebhookDeliveryLogAndReplay(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	csrf := csrfOf(cookies)

	if recorder := doJSON(t, srv, "PUT", "/v1/webhook",
		map[string]any{"url": "https://example.com/swippay-hook", "active": true},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}}); recorder.Code != http.StatusOK {
		t.Fatalf("saving the webhook returned %d %s", recorder.Code, recorder.Body.String())
	}
	queued := doJSON(t, srv, "POST", "/v1/webhook/test", map[string]any{},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}})
	if queued.Code != http.StatusAccepted {
		t.Fatalf("test event returned %d %s", queued.Code, queued.Body.String())
	}

	list := doJSON(t, srv, "GET", "/v1/webhook/deliveries", nil, requestOptions{cookies: cookies})
	if list.Code != http.StatusOK {
		t.Fatalf("delivery log returned %d", list.Code)
	}
	var listBody struct {
		Deliveries []struct {
			ID    string `json:"id"`
			Event string `json:"event"`
		} `json:"deliveries"`
	}
	decodeInto(t, list.Body.Bytes(), &listBody)
	if len(listBody.Deliveries) != 1 || listBody.Deliveries[0].Event != "webhook.test" {
		t.Fatalf("delivery log = %#v", listBody.Deliveries)
	}

	replay := doJSON(t, srv, "POST", "/v1/webhook/deliveries/"+listBody.Deliveries[0].ID+"/replay",
		map[string]any{}, requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}})
	if replay.Code != http.StatusAccepted {
		t.Fatalf("replay returned %d %s", replay.Code, replay.Body.String())
	}
	after := doJSON(t, srv, "GET", "/v1/webhook/deliveries", nil, requestOptions{cookies: cookies})
	var afterBody struct {
		Deliveries []struct {
			ReplayedFrom string `json:"replayed_from"`
		} `json:"deliveries"`
	}
	decodeInto(t, after.Body.Bytes(), &afterBody)
	if len(afterBody.Deliveries) != 2 {
		t.Fatalf("after replay the log has %d rows", len(afterBody.Deliveries))
	}
	if afterBody.Deliveries[0].ReplayedFrom == "" {
		t.Fatalf("the replay row does not point at the original: %#v", afterBody.Deliveries[0])
	}
	// A delivery belonging to someone else is not found.
	missing := doJSON(t, srv, "POST", "/v1/webhook/deliveries/"+uuid.NewString()+"/replay",
		map[string]any{}, requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrf}})
	if missing.Code != http.StatusNotFound {
		t.Fatalf("replaying an unknown delivery returned %d", missing.Code)
	}
}

// Keyset paging must return every row exactly once, and search and the date
// filter must be real predicates rather than a client-side trim.
func TestTransactionPagingSearchAndDateFilter(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, cookies)

	now := time.Now().UTC()
	seedTransactionAt(t, srv, merchantID, "PAGEAAA001", "order-p1", store.StateVerified, 10000, now.Add(-4*time.Minute))
	seedTransactionAt(t, srv, merchantID, "PAGEAAA002", "order-p2", store.StateVerified, 20000, now.Add(-3*time.Minute))
	seedTransactionAt(t, srv, merchantID, "PAGEAAA003", "order-p3", store.StateRejected, 30000, now.Add(-2*time.Minute))
	seedTransactionAt(t, srv, merchantID, "PAGEAAA004", "order-p4", store.StateVerified, 40000, now.Add(-1*time.Minute))
	seedTransactionAt(t, srv, merchantID, "PAGEAAA005", "order-p5", store.StateUnderReview, 50000, now)

	type page struct {
		Transactions []struct {
			ID    string `json:"id"`
			TrxID string `json:"trx_id"`
		} `json:"transactions"`
		Pagination struct {
			NextCursor string `json:"next_cursor"`
			HasMore    bool   `json:"has_more"`
			Total      int64  `json:"total"`
		} `json:"pagination"`
	}
	fetch := func(path string) page {
		t.Helper()
		recorder := doJSON(t, srv, "GET", path, nil, requestOptions{cookies: cookies})
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s returned %d %s", path, recorder.Code, recorder.Body.String())
		}
		var body page
		decodeInto(t, recorder.Body.Bytes(), &body)
		return body
	}

	first := fetch("/v1/transactions?limit=2")
	if len(first.Transactions) != 2 || !first.Pagination.HasMore || first.Pagination.Total != 5 {
		t.Fatalf("first page = %#v", first.Pagination)
	}
	if first.Transactions[0].TrxID != "PAGEAAA005" {
		t.Fatalf("newest first is broken: %s", first.Transactions[0].TrxID)
	}

	second := fetch("/v1/transactions?limit=2&cursor=" + first.Pagination.NextCursor)
	if len(second.Transactions) != 2 || !second.Pagination.HasMore {
		t.Fatalf("second page = %#v", second.Pagination)
	}
	third := fetch("/v1/transactions?limit=2&cursor=" + second.Pagination.NextCursor)
	if len(third.Transactions) != 1 || third.Pagination.HasMore {
		t.Fatalf("third page = %#v", third.Pagination)
	}

	// Every row appears exactly once across the three pages.
	seen := map[string]bool{}
	for _, p := range []page{first, second, third} {
		for _, item := range p.Transactions {
			if seen[item.ID] {
				t.Fatalf("row %s appeared twice", item.ID)
			}
			seen[item.ID] = true
		}
	}
	if len(seen) != 5 {
		t.Fatalf("saw %d rows across the pages, want 5", len(seen))
	}

	// Search matches the trx id.
	found := fetch("/v1/transactions?q=PAGEAAA003")
	if len(found.Transactions) != 1 || found.Transactions[0].TrxID != "PAGEAAA003" || found.Pagination.Total != 1 {
		t.Fatalf("search returned %#v", found)
	}

	// The state filter still works alongside paging.
	rejected := fetch("/v1/transactions?state=REJECTED&limit=10")
	if len(rejected.Transactions) != 1 || rejected.Pagination.Total != 1 {
		t.Fatalf("state filter returned %#v", rejected)
	}

	// A date range in the future matches nothing, while today's range matches all.
	future := time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02")
	empty := fetch("/v1/transactions?from=" + future)
	if len(empty.Transactions) != 0 || empty.Pagination.Total != 0 {
		t.Fatalf("a future date range returned %#v", empty)
	}
	today := time.Now().UTC().Format("2006-01-02")
	sameDay := fetch("/v1/transactions?from=" + today + "&to=" + today)
	if sameDay.Pagination.Total != 5 {
		t.Fatalf("today's range saw %d rows, want 5", sameDay.Pagination.Total)
	}

	// Oldest first flips the order.
	oldest := fetch("/v1/transactions?sort=oldest&limit=1")
	if oldest.Transactions[0].TrxID != "PAGEAAA001" {
		t.Fatalf("oldest first returned %s", oldest.Transactions[0].TrxID)
	}

	// A malformed cursor and an impossible sort are clear 400s.
	if recorder := doJSON(t, srv, "GET", "/v1/transactions?cursor=not-a-cursor", nil, requestOptions{cookies: cookies}); recorder.Code != http.StatusBadRequest {
		t.Fatalf("a bad cursor returned %d", recorder.Code)
	}
	if recorder := doJSON(t, srv, "GET", "/v1/transactions?sort=sideways", nil, requestOptions{cookies: cookies}); recorder.Code != http.StatusBadRequest {
		t.Fatalf("a bad sort returned %d", recorder.Code)
	}
}

// The CSV export must return a real download with one row per matching payment.
func TestTransactionsCSVExport(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, cookies)
	seedTransaction(t, srv, merchantID, store.StateVerified, 125000)
	seedTransaction(t, srv, merchantID, store.StateRejected, 50000)

	recorder := doJSON(t, srv, "GET", "/v1/transactions/export.csv", nil, requestOptions{cookies: cookies})
	if recorder.Code != http.StatusOK {
		t.Fatalf("export returned %d %s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/csv") {
		t.Fatalf("content type = %q", got)
	}
	if got := recorder.Header().Get("Content-Disposition"); !strings.Contains(got, "attachment") {
		t.Fatalf("content disposition = %q", got)
	}
	rows, err := csv.NewReader(strings.NewReader(recorder.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("the export is not valid CSV: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("export has %d rows, want a header and 2 payments", len(rows))
	}
	if rows[0][3] != "trx_id" {
		t.Fatalf("unexpected header: %v", rows[0])
	}
	// The rejected filter applies to the export too.
	filtered := doJSON(t, srv, "GET", "/v1/transactions/export.csv?state=REJECTED", nil, requestOptions{cookies: cookies})
	rows, err = csv.NewReader(strings.NewReader(filtered.Body.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("the filtered export has %d rows, want a header and 1 payment", len(rows))
	}
}
