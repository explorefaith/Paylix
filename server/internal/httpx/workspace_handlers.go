package httpx

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/auth"
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

// The workspace API: team members and invitations, the merchant profile and
// password, signed-in sessions, two-factor enrolment, the payment metrics the
// dashboard charts, and the webhook delivery log. Everything here is scoped to
// the signed-in merchant by the session, and every write is audited.

const inviteTTL = 7 * 24 * time.Hour

// auditAs records one action by the signed-in identity: the actor is the member
// id when a member acted, and the merchant id when the owner did. It delegates to
// the shared audit helper so every audit row is written the same way.
func (s *Server) auditAs(r *http.Request, session sessionState, action, subjectType, subjectID string, detail map[string]any) {
	actorID := session.MemberID
	if actorID == "" {
		actorID = session.MerchantID
	}
	s.audit(r, session.MerchantID, "user", actorID, action, subjectType, subjectID, detail)
}

// --- shared list parameters --------------------------------------------------

// parseListQuery reads the shared list parameters: limit, cursor, q, from, to and
// sort. It returns a human-readable problem for anything malformed, so a panel
// gets a clear 400 instead of a silently wrong page.
func parseListQuery(r *http.Request) (store.ListQuery, string) {
	query := r.URL.Query()
	cursor, err := store.DecodeCursor(query.Get("cursor"))
	if err != nil {
		return store.ListQuery{}, "the cursor is not valid; start from the first page"
	}
	sortOrder := strings.ToLower(strings.TrimSpace(query.Get("sort")))
	if sortOrder != "" && sortOrder != "newest" && sortOrder != "oldest" {
		return store.ListQuery{}, "sort must be newest or oldest"
	}
	q := store.ListQuery{
		Limit:  pathLimit(r),
		Cursor: cursor,
		Search: strings.TrimSpace(query.Get("q")),
		Oldest: sortOrder == "oldest",
	}
	if len([]rune(q.Search)) > 100 {
		return store.ListQuery{}, "the search text is too long"
	}
	if value := strings.TrimSpace(query.Get("from")); value != "" {
		at, err := time.Parse("2006-01-02", value)
		if err != nil {
			return store.ListQuery{}, "from must be a date like 2026-12-01"
		}
		q.From = &at
	}
	if value := strings.TrimSpace(query.Get("to")); value != "" {
		at, err := time.Parse("2006-01-02", value)
		if err != nil {
			return store.ListQuery{}, "to must be a date like 2026-12-01"
		}
		q.To = &at
	}
	if q.From != nil && q.To != nil && q.To.Before(*q.From) {
		return store.ListQuery{}, "to cannot be before from"
	}
	return q, ""
}

// --- payment metrics --------------------------------------------------------

// dashboardMetrics returns the daily series and the breakdowns the charts use.
// The window is a set of inclusive UTC days.
func (s *Server) dashboardMetrics(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	from, to, problem := metricsWindow(r)
	if problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	metrics, err := s.store.DashboardMetricsFor(r.Context(), session.MerchantID, from, to)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"metrics": metrics})
}

// metricsWindow resolves ?range=today|7d|30d|90d|custom (&from=&to=YYYY-MM-DD).
func metricsWindow(r *http.Request) (time.Time, time.Time, string) {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	query := r.URL.Query()
	switch value := query.Get("range"); value {
	case "", "7d":
		return today.AddDate(0, 0, -6), today, ""
	case "today":
		return today, today, ""
	case "30d":
		return today.AddDate(0, 0, -29), today, ""
	case "90d":
		return today.AddDate(0, 0, -89), today, ""
	case "custom":
		from, fromErr := time.Parse("2006-01-02", query.Get("from"))
		to, toErr := time.Parse("2006-01-02", query.Get("to"))
		if fromErr != nil || toErr != nil {
			return today, today, "from and to must be dates like 2026-12-01"
		}
		if to.Before(from) {
			from, to = to, from
		}
		if to.Sub(from) > 366*24*time.Hour {
			return today, today, "the range cannot be longer than a year"
		}
		return from, to, ""
	default:
		return today, today, "range must be today, 7d, 30d, 90d or custom"
	}
}

// --- team -------------------------------------------------------------------

type inviteInput struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type acceptInviteInput struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}

// listTeam returns the members, the pending invitations and the roles that can be
// assigned.
func (s *Server) listTeam(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	members, err := s.store.ListMembers(r.Context(), session.MerchantID, 100)
	if err != nil {
		s.internalError(w, err)
		return
	}
	invites, err := s.store.ListInvites(r.Context(), session.MerchantID, 50)
	if err != nil {
		s.internalError(w, err)
		return
	}
	merchant, err := s.store.MerchantByID(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	// The owner is the merchant row and has no member row, so its sign-in time
	// comes from its own sessions. Without this the team list showed a dash
	// beside the owner while every member had a time.
	ownerSeen, err := s.store.OwnerLastSeen(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"owner": map[string]any{
			"id": merchant.ID, "email": merchant.Email, "role": store.RoleOwner, "last_login_at": ownerSeen,
		},
		"members": members,
		"invites": invites,
		"roles":   store.MemberRoles,
	})
}

// createInvite mints a one-time code. There is no mailer, so the code is returned
// to the owner to pass on.
func (s *Server) createInvite(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "invite:"+session.MerchantID, 20, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many invitations, try again later")
		return
	}
	var input inviteInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	email := auth.NormalizeEmail(input.Email)
	if err := auth.ValidateEmail(email); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	role := strings.ToLower(strings.TrimSpace(input.Role))
	if !store.ValidMemberRole(role) {
		writeError(w, http.StatusBadRequest, "role must be admin, operator or viewer")
		return
	}
	if taken, err := s.store.EmailTaken(r.Context(), email); err != nil {
		s.internalError(w, err)
		return
	} else if taken {
		writeError(w, http.StatusConflict, "that email already has a SwipPay account or membership")
		return
	}

	var invite store.MemberInvite
	var code string
	expiresAt := time.Now().Add(inviteTTL)
	for attempt := 0; attempt < 5; attempt++ {
		generated, err := crypto.RandomDigits(8)
		if err != nil {
			s.internalError(w, err)
			return
		}
		invite, err = s.store.CreateInvite(r.Context(), session.MerchantID, email, role, crypto.SHA256(generated), expiresAt)
		if err == nil {
			code = generated
			break
		}
		if !errors.Is(err, store.ErrConflict) {
			s.internalError(w, err)
			return
		}
	}
	if code == "" {
		writeError(w, http.StatusInternalServerError, "could not allocate an invitation code")
		return
	}
	s.auditAs(r, session, "team.invited", "member_invite", invite.ID, map[string]any{"email": email, "role": role})
	writeJSON(w, http.StatusCreated, map[string]any{
		"invite":     invite,
		"code":       code,
		"expires_at": invite.ExpiresAt,
	})
}

// acceptInvite is public: the code is the credential. It sets the new member's
// password and signs them in.
func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "invite-accept:"+s.clientIP(r), 10, 10*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input acceptInviteInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	code := strings.TrimSpace(input.Code)
	if len(code) != 8 {
		writeError(w, http.StatusUnauthorized, "that invitation code is not valid")
		return
	}
	if err := auth.ValidatePassword(input.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	passwordHash, err := crypto.HashPassword(input.Password)
	if err != nil {
		s.internalError(w, err)
		return
	}
	member, err := s.store.ConsumeInvite(r.Context(), crypto.SHA256(code), passwordHash)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusUnauthorized, "that invitation code is not valid or has expired")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, "that email already has a membership")
		default:
			s.internalError(w, err)
		}
		return
	}
	merchant, err := s.store.MerchantByID(r.Context(), member.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	csrf, err := s.startSession(w, r, member.MerchantID, member.ID, member.Role)
	if err != nil {
		s.internalError(w, err)
		return
	}
	actor := sessionState{MerchantID: member.MerchantID, MemberID: member.ID, Role: member.Role}
	s.auditAs(r, actor, "team.joined", "merchant_member", member.ID, map[string]any{"email": member.Email, "role": member.Role})
	writeJSON(w, http.StatusCreated, map[string]any{
		"merchant":   merchant,
		"member":     member,
		"csrf_token": csrf,
		"role":       member.Role,
		"user": map[string]any{
			"email": member.Email, "role": member.Role, "member_id": member.ID, "owner": false,
		},
	})
}

func (s *Server) revokeInvite(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "invitation not found")
		return
	}
	if err := s.store.RevokeInvite(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "invitation not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "team.invite_revoked", "member_invite", id, nil)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) removeTeamMember(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "member not found")
		return
	}
	// A member may remove themselves; beyond that the owner and admins manage the
	// team, which the route's role check enforces.
	if err := s.store.DeleteMember(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "member not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "team.member_removed", "merchant_member", id, nil)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) setTeamMemberRole(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "member not found")
		return
	}
	var input struct {
		Role string `json:"role"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	role := strings.ToLower(strings.TrimSpace(input.Role))
	if !store.ValidMemberRole(role) {
		writeError(w, http.StatusBadRequest, "role must be admin, operator or viewer")
		return
	}
	member, err := s.store.SetMemberRole(r.Context(), session.MerchantID, id, role)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "member not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "team.role_changed", "merchant_member", id, map[string]any{"role": role})
	writeJSON(w, http.StatusOK, map[string]any{"member": member})
}

// --- merchant profile, password and sessions --------------------------------

type profileBody struct {
	FullName       string `json:"full_name"`
	Username       string `json:"username"`
	DateOfBirth    string `json:"dob"`
	Gender         string `json:"gender"`
	BusinessType   string `json:"business_type"`
	BusinessName   string `json:"business_name"`
	ShopLogo       string `json:"shop_logo"`
	WhatsAppNumber string `json:"whatsapp_number"`
	PhoneNumber    string `json:"phone_number"`
	Country        string `json:"country"`
	City           string `json:"city"`
	Address        string `json:"address"`
	Website        string `json:"website"`
	TaxID          string `json:"tax_id"`
	LegalDocName   string `json:"legal_document_name"`
	LegalDocType   string `json:"legal_document_type"`
}

// parse validates a profile with exactly the same rules the signup form uses, so
// the two can never drift apart.
func (b profileBody) parse() (store.MerchantProfile, string) {
	return parseProfile(registerInput{
		FullName: b.FullName, Username: b.Username, DateOfBirth: b.DateOfBirth, Gender: b.Gender,
		BusinessType: b.BusinessType, BusinessName: b.BusinessName, ShopLogo: b.ShopLogo, WhatsAppNumber: b.WhatsAppNumber,
		PhoneNumber: b.PhoneNumber, Country: b.Country, City: b.City, Address: b.Address,
		Website: b.Website, TaxID: b.TaxID, LegalDocName: b.LegalDocName, LegalDocType: b.LegalDocType,
	})
}

func (s *Server) getMerchantProfile(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	merchant, err := s.store.MerchantByID(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"merchant": merchant, "role": session.Role})
}

func (s *Server) updateMerchantProfile(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	var input profileBody
	if err := decodeJSONLimit(w, r, &input, maxProfileBody); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile, problem := input.parse()
	if problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	merchant, err := s.store.UpdateMerchantProfile(r.Context(), session.MerchantID, profile)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, http.StatusConflict, "that username is already taken")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "merchant.profile_updated", "merchant", session.MerchantID, nil)
	writeJSON(w, http.StatusOK, map[string]any{"merchant": merchant})
}

// changePassword verifies the current password, replaces it, and ends every other
// session so a stolen session cannot outlive the password it was obtained with.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "password:"+session.MerchantID, 10, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.ValidatePassword(input.NewPassword); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	current, err := s.currentPasswordHash(r, session)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if !crypto.VerifyPassword(input.CurrentPassword, current) {
		writeError(w, http.StatusUnauthorized, "your current password is incorrect")
		return
	}
	hash, err := crypto.HashPassword(input.NewPassword)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if session.MemberID == "" {
		err = s.store.SetMerchantPassword(r.Context(), session.MerchantID, hash)
	} else {
		err = s.store.SetMemberPassword(r.Context(), session.MerchantID, session.MemberID, hash)
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	revoked, err := s.store.RevokeOtherSessions(r.Context(), session.MerchantID, session.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "auth.password_changed", "merchant", session.MerchantID, map[string]any{"sessions_revoked": revoked})
	writeJSON(w, http.StatusOK, map[string]any{"sessions_revoked": revoked})
}

func (s *Server) currentPasswordHash(r *http.Request, session sessionState) (string, error) {
	if session.MemberID == "" {
		return s.store.OwnerPasswordHash(r.Context(), session.MerchantID)
	}
	return s.store.MemberPasswordHash(r.Context(), session.MerchantID, session.MemberID)
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	sessions, err := s.store.ListSessions(r.Context(), session.MerchantID, 50)
	if err != nil {
		s.internalError(w, err)
		return
	}
	for i := range sessions {
		sessions[i].Current = sessions[i].ID == session.ID
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

func (s *Server) revokeSession(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	if id == session.ID {
		writeError(w, http.StatusBadRequest, "that is the session you are using; sign out instead")
		return
	}
	if err := s.store.RevokeSession(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "auth.session_revoked", "session", id, nil)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) revokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	revoked, err := s.store.RevokeOtherSessions(r.Context(), session.MerchantID, session.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "auth.sessions_revoked", "merchant", session.MerchantID, map[string]any{"count": revoked})
	writeJSON(w, http.StatusOK, map[string]any{"sessions_revoked": revoked})
}

// --- two-factor -------------------------------------------------------------

type twoFactorCode struct {
	Code string `json:"code"`
}

func (s *Server) twoFactorStatus(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	credential, err := s.store.TOTPFor(r.Context(), session.MerchantID, session.MemberID)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "confirmed": false, "recovery_codes_remaining": 0})
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":                  credential.ConfirmedAt != nil,
		"confirmed":                credential.ConfirmedAt != nil,
		"recovery_codes_remaining": len(credential.RecoveryHashes),
		"confirmed_at":             credential.ConfirmedAt,
	})
}

// twoFactorSetup starts enrolment: a fresh secret is generated and returned once,
// together with the otpauth URI an authenticator app scans. It stays unconfirmed
// until a code proves the app works.
func (s *Server) twoFactorSetup(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "2fa:"+session.MerchantID, 10, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	secret, encoded, err := auth.NewTOTPSecret()
	if err != nil {
		s.internalError(w, err)
		return
	}
	encrypted, err := s.encryptor.Encrypt(secret, []byte("totp-secret"))
	if err != nil {
		s.internalError(w, err)
		return
	}
	if err := s.store.SaveTOTPSecret(r.Context(), session.MerchantID, session.MemberID, encrypted); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, http.StatusConflict, "two-factor is already enabled; turn it off with a code before starting again")
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"secret":                encoded,
		"provisioning_uri":      auth.TOTPProvisioningURI("SwipPay", session.Email, encoded),
		"recovery_codes_issued": 0,
	})
}

// twoFactorConfirm proves the app works by checking one code, then hands over the
// recovery codes, which are shown once and stored hashed.
func (s *Server) twoFactorConfirm(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "2fa:"+session.MerchantID, 10, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input twoFactorCode
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	credential, err := s.store.TOTPFor(r.Context(), session.MerchantID, session.MemberID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, "start two-factor setup first")
			return
		}
		s.internalError(w, err)
		return
	}
	secret, err := s.encryptor.Decrypt(credential.SecretEncrypted, []byte("totp-secret"))
	if err != nil {
		s.internalError(w, err)
		return
	}
	if _, ok := auth.VerifyTOTP(secret, input.Code, time.Now()); !ok {
		writeError(w, http.StatusBadRequest, "that code is not valid; check your device clock and try again")
		return
	}
	codes, hashes, err := auth.NewRecoveryCodes(10)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if err := s.store.ConfirmTOTP(r.Context(), session.MerchantID, session.MemberID, hashes); err != nil {
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "auth.two_factor_enabled", "merchant", session.MerchantID, nil)
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":        true,
		"recovery_codes": codes,
		"notice":         "Store these somewhere safe. Each works once, and they are the only way in if you lose the authenticator.",
	})
}

// twoFactorDisable requires a live code (or a recovery code) so a stolen session
// cannot turn the second factor off.
func (s *Server) twoFactorDisable(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	var input twoFactorCode
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	credential, err := s.store.TOTPFor(r.Context(), session.MerchantID, session.MemberID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, "two-factor is not enabled")
			return
		}
		s.internalError(w, err)
		return
	}
	secret, err := s.encryptor.Decrypt(credential.SecretEncrypted, []byte("totp-secret"))
	if err != nil {
		s.internalError(w, err)
		return
	}
	ok := false
	if credential.ConfirmedAt != nil {
		if _, valid := auth.VerifyTOTP(secret, input.Code, time.Now()); valid {
			ok = true
		} else if used, err := s.store.ConsumeRecoveryCode(r.Context(), credential.ID, auth.HashRecoveryCode(input.Code)); err == nil && used {
			ok = true
		}
	} else {
		// Never confirmed, so nothing is protecting the account yet.
		ok = true
	}
	if !ok {
		writeError(w, http.StatusUnauthorized, "that code is not valid")
		return
	}
	if err := s.store.DeleteTOTP(r.Context(), session.MerchantID, session.MemberID); err != nil {
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "auth.two_factor_disabled", "merchant", session.MerchantID, nil)
	writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
}

// --- webhook delivery log ---------------------------------------------------

func (s *Server) listDeliveries(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	entries, err := s.store.ListDeliveries(r.Context(), session.MerchantID, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deliveries": entries})
}

func (s *Server) replayDelivery(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "webhook-replay:"+session.MerchantID, 60, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many delivery replays, try again later")
		return
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "delivery not found")
		return
	}
	entry, err := s.store.ReplayDelivery(r.Context(), session.MerchantID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "delivery not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "webhook.delivery_replayed", "webhook_delivery", entry.ID, map[string]any{"replayed_from": id})
	writeJSON(w, http.StatusAccepted, map[string]any{"delivery": entry})
}

// testWebhook queues a synthetic event so a merchant can prove their endpoint and
// signature check work before a real payment depends on it.
func (s *Server) testWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "webhook-test:"+session.MerchantID, 10, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many test events, try again later")
		return
	}
	hooks, err := s.store.ListWebhooks(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if len(hooks) == 0 {
		writeError(w, http.StatusBadRequest, "save a webhook URL first")
		return
	}
	// A test event goes to every active endpoint. It only needs at least one.
	var webhook store.Webhook
	for _, hook := range hooks {
		if hook.Active {
			webhook = hook
			break
		}
	}
	if webhook.ID == "" {
		writeError(w, http.StatusBadRequest, "the webhook endpoints are switched off; turn one on first")
		return
	}
	payload, err := webhookTestPayload()
	if err != nil {
		s.internalError(w, err)
		return
	}
	if err := s.store.QueueDelivery(r.Context(), session.MerchantID, "webhook.test", payload); err != nil {
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "webhook.test_queued", "webhook", webhook.ID, nil)
	writeJSON(w, http.StatusAccepted, map[string]any{"queued": true, "event": "webhook.test"})
}

// webhookTestPayload is the body of a synthetic webhook.test event. It has the
// same shape as a real verification event, so a receiver can exercise its
// signature check and its handler before a real payment depends on them.
func webhookTestPayload() ([]byte, error) {
	return json.Marshal(map[string]any{
		"event":      "webhook.test",
		"created_at": time.Now().UTC().Format(time.RFC3339),
		"test":       true,
		"data": map[string]any{
			"result":       "verified",
			"provider":     "bkash",
			"trx_id":       "TEST0000001",
			"amount_paisa": 125000,
			"order_id":     "test-order-1",
		},
		"note": "Synthetic event from the SwipPay dashboard. No payment happened.",
	})
}

// --- CSV exports ------------------------------------------------------------

// exportLimit caps an export. It is high enough for a real month of payments and
// low enough that one request cannot pull an unbounded table.
const exportLimit = 10000

// csvTaka renders paisa as taka with two decimals, without floating point.
func csvTaka(paisa int64) string {
	sign := ""
	if paisa < 0 {
		sign, paisa = "-", -paisa
	}
	return fmt.Sprintf("%s%d.%02d", sign, paisa/100, paisa%100)
}

// csvSafeCell prefixes a leading formula character so a spreadsheet does not
// run a merchant-written value (=cmd, +cmd, -cmd, @cmd, tab/CR-led) as code.
func csvSafeCell(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	}
	return value
}

func csvRow(cells []string) []string {
	out := make([]string, len(cells))
	for i, cell := range cells {
		out[i] = csvSafeCell(cell)
	}
	return out
}

// writeCSVHeader sets up a download and returns the csv writer to fill in.
func writeCSVHeader(w http.ResponseWriter, name string) *csv.Writer {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="swippay-`+name+`-`+time.Now().UTC().Format("2006-01-02")+`.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	return csv.NewWriter(w)
}

// exportTransactions streams the transactions that match the current filters as
// CSV. It starts from the first row regardless of any cursor the caller sent,
// and pages internally so the response stays bounded.
func (s *Server) exportTransactions(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	state := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("state")))
	provider := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("provider")))
	if state != "" && !validState(state) {
		writeError(w, http.StatusBadRequest, "state is not a known transaction state")
		return
	}
	if provider != "" && !validProvider(provider) {
		writeError(w, http.StatusBadRequest, "provider is not known")
		return
	}
	query, problem := parseListQuery(r)
	if problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	query.Cursor = nil

	out := writeCSVHeader(w, "transactions")
	defer out.Flush()
	_ = out.Write([]string{"created_at", "occurred_at", "provider", "trx_id", "amount_paisa", "amount_taka",
		"sender_number", "reference", "state", "risk_level", "risk_score", "claimed_order_id", "reviewed_at"})
	written := 0
	for written < exportLimit {
		items, meta, err := s.store.ListTransactionsPage(r.Context(), session.MerchantID, state, provider, query)
		if err != nil {
			// The headers are already sent, so the honest thing is to stop and log.
			log.Printf("export transactions: %v", err)
			return
		}
		for _, item := range items {
			_ = out.Write(csvRow([]string{
				item.CreatedAt.UTC().Format(time.RFC3339),
				item.OccurredAt.UTC().Format(time.RFC3339),
				item.Provider, item.TrxID, strconv.FormatInt(item.AmountPaisa, 10), csvTaka(item.AmountPaisa),
				item.SenderNumber, item.Reference, item.State, item.RiskLevel,
				strconv.Itoa(item.RiskScore), derefString(item.ClaimedOrderID), formatOptionalTime(item.ReviewedAt),
			}))
			written++
			if written >= exportLimit {
				break
			}
		}
		if !meta.HasMore || meta.NextCursor == "" || written >= exportLimit {
			break
		}
		cursor, err := store.DecodeCursor(meta.NextCursor)
		if err != nil {
			break
		}
		query.Cursor = cursor
	}
}

// exportOrders streams the orders that match the current filters as CSV.
func (s *Server) exportOrders(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	state := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("state")))
	if state != "" && !validState(state) {
		writeError(w, http.StatusBadRequest, "state is not a known order state")
		return
	}
	query, problem := parseListQuery(r)
	if problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	query.Cursor = nil

	out := writeCSVHeader(w, "orders")
	defer out.Flush()
	_ = out.Write([]string{"order_id", "state", "expected_amount_paisa", "amount_taka", "reference",
		"matched_transaction_id", "risk_level", "risk_score", "reviewed_at", "review_verification_ref", "first_seen_at", "updated_at"})
	written := 0
	for written < exportLimit {
		items, meta, err := s.store.ListOrdersPage(r.Context(), session.MerchantID, state, query)
		if err != nil {
			log.Printf("export orders: %v", err)
			return
		}
		for _, item := range items {
			amount := ""
			taka := ""
			if item.ExpectedAmountPaisa != nil {
				amount = strconv.FormatInt(*item.ExpectedAmountPaisa, 10)
				taka = csvTaka(*item.ExpectedAmountPaisa)
			}
			_ = out.Write(csvRow([]string{
				item.OrderID, item.State, amount, taka, item.Reference,
				derefString(item.MatchedTransactionID), item.RiskLevel, strconv.Itoa(item.RiskScore),
				formatOptionalTime(item.ReviewedAt), item.ReviewVerificationRef,
				item.FirstSeenAt.UTC().Format(time.RFC3339), item.UpdatedAt.UTC().Format(time.RFC3339),
			}))
			written++
			if written >= exportLimit {
				break
			}
		}
		if !meta.HasMore || meta.NextCursor == "" || written >= exportLimit {
			break
		}
		cursor, err := store.DecodeCursor(meta.NextCursor)
		if err != nil {
			break
		}
		query.Cursor = cursor
	}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
