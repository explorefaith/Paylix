package httpx

import (
	"context"
	"encoding/csv"
	"net/http"
	"strings"
	"testing"
	"time"

	"swippay/server/internal/store"
)

type workspaceTransaction struct {
	ID          string
	Provider    string
	TrxID       string
	AmountPaisa int64
	Sender      string
	Reference   string
	State       string
	RiskScore   int
	RiskLevel   string
	RiskFactors string
}

func seedWorkspaceTransaction(t *testing.T, srv *Server, merchantID string, input workspaceTransaction) string {
	t.Helper()
	if input.RiskFactors == "" {
		input.RiskFactors = "[]"
	}
	occurred := time.Now().UTC().Add(-time.Duration(len(input.TrxID)) * time.Second)
	var id string
	if err := srv.store.Pool().QueryRow(context.Background(),
		`INSERT INTO transactions
		   (merchant_id, provider, trx_id, amount_paisa, sender_number, reference, occurred_at,
		    state, risk_score, risk_level, risk_factors, risk_rule_version)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, 'risk-v1')
		 RETURNING id::text`,
		merchantID, input.Provider, input.TrxID, input.AmountPaisa, input.Sender, input.Reference,
		occurred, input.State, input.RiskScore, input.RiskLevel, input.RiskFactors).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}




func TestTransactionsWorkspaceFlow(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	ownerMerchant := ownerMerchantID(t, srv, ownerCookies)
	ownerHeaders := map[string]string{"X-CSRF-Token": csrfOf(ownerCookies)}
	_, operatorCookies := memberSession(t, srv, ownerMerchant, store.RoleOperator, "operator-workspace-123")
	operatorHeaders := map[string]string{"X-CSRF-Token": csrfOf(operatorCookies)}
	_, viewerCookies := memberSession(t, srv, ownerMerchant, store.RoleViewer, "viewer-workspace-123")
	viewerHeaders := map[string]string{"X-CSRF-Token": csrfOf(viewerCookies)}

	otherCookies := registerMerchant(t, srv)
	otherMerchant := ownerMerchantID(t, srv, otherCookies)

	factors := `[{"kind":"new_payer","severity":"low","score":18,"confidence":"inferred","reason":"First payment from this number"}]`
	lowID := seedWorkspaceTransaction(t, srv, ownerMerchant, workspaceTransaction{
		Provider: "bkash", TrxID: "WS0000001", AmountPaisa: 125000, Sender: "01712345678",
		Reference: "order-1001", State: store.StatePending, RiskScore: 18, RiskLevel: "low", RiskFactors: factors,
	})
	reviewID := seedWorkspaceTransaction(t, srv, ownerMerchant, workspaceTransaction{
		Provider: "nagad", TrxID: "WS0000002", AmountPaisa: 50000, Sender: "01822223333",
		Reference: "order-1002", State: store.StateUnderReview, RiskScore: 72, RiskLevel: "high",
	})
	duplicateID := seedWorkspaceTransaction(t, srv, ownerMerchant, workspaceTransaction{
		Provider: "rocket", TrxID: "WS0000003", AmountPaisa: 90000, Sender: "01933334444",
		Reference: "=formula-ref", State: store.StateFraudSuspected, RiskScore: 90, RiskLevel: "critical",
	})
	otherID := seedWorkspaceTransaction(t, srv, otherMerchant, workspaceTransaction{
		Provider: "bkash", TrxID: "WSOTHER1", AmountPaisa: 77700, Sender: "01700000000",
		Reference: "other-order", State: store.StateVerified, RiskScore: 5, RiskLevel: "low",
	})
	if _, err := srv.store.Pool().Exec(context.Background(),
		`INSERT INTO fraud_events (merchant_id, kind, severity, risk_score, transaction_id)
		 VALUES ($1, 'duplicate_transaction', 'critical', 90, $2)`, ownerMerchant, duplicateID); err != nil {
		t.Fatal(err)
	}
	_ = otherID

	type listBody struct {
		Transactions []struct {
			ID           string             `json:"id"`
			Provider     string             `json:"provider"`
			TrxID        string             `json:"trx_id"`
			AmountPaisa  int64              `json:"amount_paisa"`
			State        string             `json:"state"`
			SenderMasked string             `json:"sender_masked"`
			RiskScore    int                `json:"risk_score"`
			RiskLevel    string             `json:"risk_level"`
			RiskFactors  []store.RiskFactor `json:"risk_factors"`
			HasDuplicate bool               `json:"has_duplicate"`
			SenderNumber *string            `json:"sender_number"`
		} `json:"transactions"`
		Pagination struct {
			Page       int   `json:"page"`
			PageSize   int   `json:"page_size"`
			Total      int64 `json:"total"`
			TotalPages int   `json:"total_pages"`
			HasMore    bool  `json:"has_more"`
		} `json:"pagination"`
	}
	fetchList := func(path string) listBody {
		t.Helper()
		recorder := doJSON(t, srv, "GET", path, nil, requestOptions{cookies: ownerCookies})
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s returned %d %s", path, recorder.Code, recorder.Body.String())
		}
		var body listBody
		decodeInto(t, recorder.Body.Bytes(), &body)
		return body
	}

	pageOne := fetchList("/v1/transactions?page=1&limit=2&sort=amount_desc")
	if pageOne.Pagination.Total != 3 || pageOne.Pagination.TotalPages != 2 || !pageOne.Pagination.HasMore {
		t.Fatalf("page metadata = %#v", pageOne.Pagination)
	}
	if len(pageOne.Transactions) != 2 || pageOne.Transactions[0].TrxID != "WS0000001" || pageOne.Transactions[1].TrxID != "WS0000003" {
		t.Fatalf("amount sort page one = %#v", pageOne.Transactions)
	}
	if pageOne.Transactions[0].SenderMasked == "" || pageOne.Transactions[0].SenderMasked == "01712345678" || pageOne.Transactions[0].SenderNumber != nil {
		t.Fatalf("sender masking leaked the raw number: %#v", pageOne.Transactions[0])
	}
	if len(pageOne.Transactions[0].RiskFactors) != 1 || pageOne.Transactions[0].RiskFactors[0].Score != 18 {
		t.Fatalf("risk factors were not returned: %#v", pageOne.Transactions[0].RiskFactors)
	}
	pageTwo := fetchList("/v1/transactions?page=2&limit=2&sort=amount_desc")
	if len(pageTwo.Transactions) != 1 || pageTwo.Transactions[0].TrxID != "WS0000002" {
		t.Fatalf("amount sort page two = %#v", pageTwo.Transactions)
	}

	received := fetchList("/v1/transactions?state=RECEIVED")
	if received.Pagination.Total != 1 || len(received.Transactions) != 1 || received.Transactions[0].ID != lowID {
		t.Fatalf("received filter = %#v", received)
	}
	duplicates := fetchList("/v1/transactions?state=DUPLICATE")
	if duplicates.Pagination.Total != 1 || len(duplicates.Transactions) != 1 || duplicates.Transactions[0].ID != duplicateID || !duplicates.Transactions[0].HasDuplicate {
		t.Fatalf("duplicate filter = %#v", duplicates)
	}
	highRisk := fetchList("/v1/transactions?risk=high")
	if highRisk.Pagination.Total != 1 || highRisk.Transactions[0].ID != reviewID {
		t.Fatalf("risk filter = %#v", highRisk)
	}
	combined := fetchList("/v1/transactions?provider=nagad&risk=high&q=500")
	if combined.Pagination.Total != 1 || combined.Transactions[0].ID != reviewID {
		t.Fatalf("combined provider/risk/amount search = %#v", combined)
	}
	orderSearch := fetchList("/v1/transactions?q=order-1001")
	if orderSearch.Pagination.Total != 1 || orderSearch.Transactions[0].ID != lowID {
		t.Fatalf("order search = %#v", orderSearch)
	}
	senderSearch := fetchList("/v1/transactions?q=01712345678")
	if senderSearch.Pagination.Total != 1 || senderSearch.Transactions[0].ID != lowID {
		t.Fatalf("sender search = %#v", senderSearch)
	}

	
	if recorder := doJSON(t, srv, "GET", "/v1/transactions/"+lowID, nil, requestOptions{cookies: otherCookies}); recorder.Code != http.StatusNotFound {
		t.Fatalf("cross-merchant detail returned %d", recorder.Code)
	}
	if recorder := doJSON(t, srv, "POST", "/v1/transactions/"+lowID+"/review",
		map[string]string{"decision": "start_review"}, requestOptions{cookies: otherCookies, headers: map[string]string{"X-CSRF-Token": csrfOf(otherCookies)}}); recorder.Code != http.StatusNotFound {
		t.Fatalf("cross-merchant review returned %d", recorder.Code)
	}

	
	if recorder := doJSON(t, srv, "POST", "/v1/transactions/"+lowID+"/review",
		map[string]string{"decision": "start_review"}, requestOptions{cookies: viewerCookies, headers: viewerHeaders}); recorder.Code != http.StatusForbidden {
		t.Fatalf("viewer review returned %d %s", recorder.Code, recorder.Body.String())
	}

	start := doJSON(t, srv, "POST", "/v1/transactions/"+lowID+"/review",
		map[string]string{"decision": "start_review", "note": "Checking with the provider"}, requestOptions{cookies: operatorCookies, headers: operatorHeaders})
	if start.Code != http.StatusOK || !strings.Contains(start.Body.String(), `"state":"UNDER_REVIEW"`) {
		t.Fatalf("start review returned %d %s", start.Code, start.Body.String())
	}
	missingRef := doJSON(t, srv, "POST", "/v1/transactions/"+lowID+"/review",
		map[string]string{"decision": "approve", "note": "Confirmed by bank statement"}, requestOptions{cookies: operatorCookies, headers: operatorHeaders})
	if missingRef.Code != http.StatusBadRequest {
		t.Fatalf("approve without verification ref returned %d", missingRef.Code)
	}
	approved := doJSON(t, srv, "POST", "/v1/transactions/"+lowID+"/review",
		map[string]string{"decision": "approve", "note": "Confirmed by bank statement", "verification_reference": "BANK-REF-1234"},
		requestOptions{cookies: operatorCookies, headers: operatorHeaders})
	if approved.Code != http.StatusOK || !strings.Contains(approved.Body.String(), `"state":"VERIFIED"`) {
		t.Fatalf("approve returned %d %s", approved.Code, approved.Body.String())
	}

	
	noReason := doJSON(t, srv, "POST", "/v1/transactions/"+reviewID+"/review",
		map[string]string{"decision": "reject"}, requestOptions{cookies: ownerCookies, headers: ownerHeaders})
	if noReason.Code != http.StatusBadRequest {
		t.Fatalf("reject without reason returned %d", noReason.Code)
	}
	rejected := doJSON(t, srv, "POST", "/v1/transactions/"+reviewID+"/review",
		map[string]string{"decision": "reject", "note": "Amount did not match the order"}, requestOptions{cookies: ownerCookies, headers: ownerHeaders})
	if rejected.Code != http.StatusOK || !strings.Contains(rejected.Body.String(), `"state":"REJECTED"`) {
		t.Fatalf("reject returned %d %s", rejected.Code, rejected.Body.String())
	}

	
	
	if recorder := doJSON(t, srv, "POST", "/v1/transactions/"+duplicateID+"/review",
		map[string]string{"decision": "start_review"}, requestOptions{cookies: ownerCookies, headers: ownerHeaders}); recorder.Code != http.StatusOK {
		t.Fatalf("duplicate start review returned %d %s", recorder.Code, recorder.Body.String())
	}
	duplicateApprove := doJSON(t, srv, "POST", "/v1/transactions/"+duplicateID+"/review",
		map[string]string{"decision": "approve", "note": "Trying to approve duplicate", "verification_reference": "BANK-REF-9999"},
		requestOptions{cookies: ownerCookies, headers: ownerHeaders})
	if duplicateApprove.Code != http.StatusConflict || !strings.Contains(duplicateApprove.Body.String(), "duplicate") {
		t.Fatalf("duplicate approve returned %d %s", duplicateApprove.Code, duplicateApprove.Body.String())
	}
	note := doJSON(t, srv, "POST", "/v1/transactions/"+duplicateID+"/review",
		map[string]string{"decision": "note", "note": "Escalated to support"}, requestOptions{cookies: ownerCookies, headers: ownerHeaders})
	if note.Code != http.StatusOK || !strings.Contains(note.Body.String(), `"state":"UNDER_REVIEW"`) {
		t.Fatalf("note returned %d %s", note.Code, note.Body.String())
	}

	
	detailRecorder := doJSON(t, srv, "GET", "/v1/transactions/"+duplicateID, nil, requestOptions{cookies: ownerCookies})
	if detailRecorder.Code != http.StatusOK {
		t.Fatalf("detail returned %d %s", detailRecorder.Code, detailRecorder.Body.String())
	}
	var detail struct {
		Transaction struct {
			State                 string `json:"state"`
			SenderMasked          string `json:"sender_masked"`
			ReviewNote            string `json:"review_note"`
			ReviewVerificationRef string `json:"review_verification_ref"`
			VerifiedBy            string `json:"verified_by"`
		} `json:"transaction"`
		AuditEntries []struct {
			Action string         `json:"action"`
			Detail map[string]any `json:"detail"`
		} `json:"audit_entries"`
		Activity    []map[string]any `json:"activity"`
		OriginalMsg *string          `json:"original_message"`
		Evidence    []map[string]any `json:"evidence"`
	}
	decodeInto(t, detailRecorder.Body.Bytes(), &detail)
	if detail.Transaction.State != store.StateUnderReview {
		t.Fatalf("detail transaction = %#v", detail.Transaction)
	}
	if detail.Transaction.SenderMasked == "01933334444" || detail.Transaction.SenderMasked == "" {
		t.Fatalf("detail sender = %q", detail.Transaction.SenderMasked)
	}
	if detail.OriginalMsg != nil {
		t.Fatalf("unexpected decrypted message for transaction without SMS: %q", *detail.OriginalMsg)
	}
	if len(detail.AuditEntries) != 2 || len(detail.Activity) == 0 {
		t.Fatalf("review trail missing: audits=%#v activity=%#v", detail.AuditEntries, detail.Activity)
	}
	foundNote := false
	for _, entry := range detail.AuditEntries {
		if entry.Action == "transaction.note_added" && entry.Detail["reason"] == "Escalated to support" {
			foundNote = true
		}
	}
	if !foundNote {
		t.Fatalf("the internal note was not audited: %#v", detail.AuditEntries)
	}

	approvedDetail := doJSON(t, srv, "GET", "/v1/transactions/"+lowID, nil, requestOptions{cookies: ownerCookies})
	var approvedBody struct {
		Transaction struct {
			State                 string `json:"state"`
			ReviewNote            string `json:"review_note"`
			ReviewVerificationRef string `json:"review_verification_ref"`
			VerifiedBy            string `json:"verified_by"`
		} `json:"transaction"`
	}
	decodeInto(t, approvedDetail.Body.Bytes(), &approvedBody)
	if approvedBody.Transaction.State != store.StateVerified ||
		approvedBody.Transaction.ReviewNote != "Confirmed by bank statement" ||
		approvedBody.Transaction.ReviewVerificationRef != "BANK-REF-1234" ||
		approvedBody.Transaction.VerifiedBy == "" {
		t.Fatalf("approved review was not persisted: %#v", approvedBody.Transaction)
	}

	
	exportRecorder := doJSON(t, srv, "GET", "/v1/transactions/export.csv?state=UNDER_REVIEW&page=2", nil, requestOptions{cookies: ownerCookies})
	if exportRecorder.Code != http.StatusOK {
		t.Fatalf("filtered export returned %d %s", exportRecorder.Code, exportRecorder.Body.String())
	}
	rows, err := csv.NewReader(strings.NewReader(exportRecorder.Body.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("filtered export rows = %d: %v", len(rows), rows)
	}
	wantHeader := "provider,date,status,trx_id,amount_bdt,risk_percent,order_id,reference,sender_masked,recorded_at,transaction_id"
	if strings.Join(rows[0], ",") != wantHeader {
		t.Fatalf("export header = %v", rows[0])
	}
	if rows[1][3] != "WS0000003" || rows[1][7] != "'=formula-ref" {
		t.Fatalf("export row = %v", rows[1])
	}
	if strings.Contains(exportRecorder.Body.String(), "WSOTHER1") {
		t.Fatal("another merchant's transaction leaked into the export")
	}

	
	if recorder := doJSON(t, srv, "GET", "/v1/transactions?state=NOPE", nil, requestOptions{cookies: ownerCookies}); recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown state returned %d", recorder.Code)
	}
	if recorder := doJSON(t, srv, "GET", "/v1/transactions?provider=nope", nil, requestOptions{cookies: ownerCookies}); recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown provider returned %d", recorder.Code)
	}
}
