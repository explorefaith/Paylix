package httpx

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"paylix/server/internal/crypto"
	"paylix/server/internal/fraud"
	"paylix/server/internal/store"
	"paylix/server/internal/verify"
)

// checkoutSessionTTL is how long a hosted checkout link stays usable. A Server
// built without going through config.Load falls back to the default rather than
// handing out links that expired the moment they were created.
func (s *Server) checkoutSessionTTL() time.Duration {
	if s.cfg.CheckoutTTL <= 0 {
		return 30 * time.Minute
	}
	return s.cfg.CheckoutTTL
}

func (s *Server) checkoutURL(token string) string {
	return strings.TrimRight(s.cfg.PublicURL, "/") + "/checkout/" + token
}

type checkoutProviderView struct {
	Provider    string `json:"provider"`
	DisplayName string `json:"display_name"`
}

// checkoutSessionView is what a buyer is allowed to see about their own session.
// It carries no merchant id, no device and no API key: the token in the URL is
// the whole credential, so the answer is limited to what the receipt needs.
type checkoutSessionView struct {
	Reference       string     `json:"reference"`
	OrderID         string     `json:"order_id"`
	AmountPaisa     int64      `json:"amount_paisa"`
	State           string     `json:"state"`
	Result          string     `json:"result,omitempty"`
	Provider        string     `json:"provider,omitempty"`
	ProviderName    string     `json:"provider_name,omitempty"`
	TrxID           string     `json:"trx_id,omitempty"`
	Payer           string     `json:"payer,omitempty"`
	Merchant        string     `json:"merchant"`
	MerchantPhone   string     `json:"merchant_phone,omitempty"`
	MerchantLogo    string     `json:"merchant_logo,omitempty"`
	MerchantAddress string     `json:"merchant_address,omitempty"`
	MerchantWebsite string     `json:"merchant_website,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	ExpiresAt       time.Time  `json:"expires_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

type checkoutSessionResponse struct {
	Session   checkoutSessionView    `json:"session"`
	Providers []checkoutProviderView `json:"providers"`
	// ServerTime lets the checkout page measure the buyer's clock skew, so its
	// expiry countdown follows the server's clock rather than the phone's.
	ServerTime time.Time `json:"server_time"`
}

// registerCheckoutOrder is the server-trusted step: a secret key (or a signed-in
// dashboard session, server-side only) declares the order and amount before any
// browser-facing publishable key may open a checkout for it. A publishable key
// alone can never choose an amount.
func (s *Server) registerCheckoutOrder(w http.ResponseWriter, r *http.Request) {
	key, _ := apiKeyFrom(r.Context())
	if !s.allow(r.Context(), "checkout-order-register:"+key.MerchantID, 300, time.Minute) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many checkout orders, try again later")
		return
	}
	var input struct {
		OrderID string `json:"order_id"`
		Amount  int64  `json:"amount"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	orderID := strings.TrimSpace(input.OrderID)
	if err := verify.ValidateOrderID(orderID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := verify.ValidateAmount(input.Amount); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	order, err := s.store.RegisterCheckoutOrder(r.Context(), key.MerchantID, orderID, input.Amount,
		time.Now().UTC().Add(s.checkoutSessionTTL()))
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "this order was already registered with a different amount")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"order_id":     order.OrderID,
		"amount_paisa": order.AmountPaisa,
		"expires_at":   order.ExpiresAt,
	})
}

// createCheckoutSession opens a payment window. It needs a publishable key, and
// the amount and the order must match an order the merchant's server already
// registered — a public pk_ key cannot invent its own amount any more.
func (s *Server) createCheckoutSession(w http.ResponseWriter, r *http.Request) {
	key, _ := apiKeyFrom(r.Context())
	if !s.allow(r.Context(), "checkout-create:"+key.MerchantID, 120, time.Minute) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many checkout sessions, try again later")
		return
	}
	var input struct {
		OrderID string `json:"order_id"`
		Amount  int64  `json:"amount"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	orderID := strings.TrimSpace(input.OrderID)
	if err := verify.ValidateOrderID(orderID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := verify.ValidateAmount(input.Amount); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	registered, err := s.store.RegisteredCheckoutOrder(r.Context(), key.MerchantID, orderID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && registered.AmountPaisa != input.Amount) {
		writeError(w, http.StatusForbidden, "this checkout order is not registered on the server")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	token, err := crypto.RandomToken(32)
	if err != nil {
		s.internalError(w, err)
		return
	}
	session, err := s.store.CreateCheckoutSession(r.Context(), key.MerchantID, orderID,
		input.Amount, crypto.SHA256(token), time.Now().UTC().Add(s.checkoutSessionTTL()))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"session":      s.checkoutView(r, session, s.checkoutProviders(r)),
		"token":        token,
		"checkout_url": s.checkoutURL(token),
		"expires_at":   session.ExpiresAt,
	})
}

// publicCheckoutSession serves the popup page's data. The token is the only
// credential, so this route takes no key.
func (s *Server) publicCheckoutSession(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "checkout-read:"+s.clientIP(r), 240, time.Minute) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many checkout requests, try again later")
		return
	}
	session, ok := s.checkoutSessionFromToken(w, r)
	if !ok {
		return
	}
	response := s.checkoutResponse(r, session)
	writeJSON(w, http.StatusOK, response)
}

// verifyCheckoutSession is the buyer's one action: a TrxID and the provider it
// came from. The amount and the order come from the session, so a tampered page
// cannot ask for a cheaper payment than the merchant quoted.
func (s *Server) verifyCheckoutSession(w http.ResponseWriter, r *http.Request) {
	session, ok := s.checkoutSessionFromToken(w, r)
	if !ok {
		return
	}
	if !s.allow(r.Context(), "checkout-verify:"+session.ID, 20, time.Minute) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many verification attempts, try again in a minute")
		return
	}
	if session.State != store.CheckoutOpen {
		// Expiry was already answered by the token lookup; what is left here is a
		// session the buyer has to read rather than retry.
		s.writeCheckoutConflict(w, r, session)
		return
	}
	var input struct {
		Provider string `json:"provider"`
		TrxID    string `json:"trx_id"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	response, err := s.verify.Verify(r.Context(), session.MerchantID, verify.Request{
		Provider: input.Provider,
		TrxID:    input.TrxID,
		Amount:   session.ExpectedAmountPaisa,
		OrderID:  session.OrderID,
	})
	if err != nil {
		var requestError verify.RequestError
		if errors.As(err, &requestError) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	if response.Result == store.ResultVerified {
		// The transaction id is kept so the receipt, and anyone reloading the
		// page, can name the payment that settled this order.
		s.completeCheckoutSession(w, r, session, store.CheckoutVerified, response,
			s.matchedTransactionID(r, session))
		return
	}
	// A payment that has not reached the server yet is not a verdict. The session
	// stays open so the buyer can try again in a few seconds, which is the normal
	// path when the phone has not uploaded the SMS yet.
	if response.Result == store.ResultNotFound {
		writeJSON(w, http.StatusOK, map[string]any{
			"result":  response.Result,
			"session": s.checkoutView(r, session, s.checkoutProviders(r)),
			"message": "We have not received a payment with that TrxID yet. Check the number and try again in a few seconds.",
		})
		return
	}
	state := store.CheckoutFailed
	if response.Result == verify.ResultUnderReview || response.Result == verify.ResultFraudSuspected {
		state = store.CheckoutReview
	}
	s.completeCheckoutSession(w, r, session, state, response, "")
}

// completeCheckoutSession records the decision, then answers with the session as
// it now stands.
func (s *Server) completeCheckoutSession(w http.ResponseWriter, r *http.Request, session store.CheckoutSession,
	state string, response verify.Response, transactionID string) {
	err := s.store.CompleteCheckoutSession(r.Context(), session.ID, state, response.Provider,
		response.TrxID, response.Result, transactionID)
	lostRace := errors.Is(err, store.ErrNotFound)
	if err != nil && !lostRace {
		s.internalError(w, err)
		return
	}
	decided, err := s.store.CheckoutSessionByID(r.Context(), session.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	status := http.StatusOK
	if lostRace {
		// A second request that lost the race is told what the first one decided
		// rather than being allowed to decide it again.
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]any{
		"result":  decided.Result,
		"session": s.checkoutView(r, decided, s.checkoutProviders(r)),
	})
}

// matchedTransactionID reads back the transaction the verify step claimed, so a
// verified session can name it. A missing link is not an error: the payment is
// still verified.
func (s *Server) matchedTransactionID(r *http.Request, session store.CheckoutSession) string {
	order, err := s.store.GetOrder(r.Context(), session.MerchantID, session.OrderID)
	if err != nil || order.MatchedTransactionID == nil {
		return ""
	}
	return *order.MatchedTransactionID
}

func (s *Server) writeCheckoutConflict(w http.ResponseWriter, r *http.Request, session store.CheckoutSession) {
	writeJSON(w, http.StatusConflict, map[string]any{
		"error":   checkoutDecisionMessage(session),
		"session": s.checkoutView(r, session, s.checkoutProviders(r)),
	})
}

// checkoutDecisionMessage explains a session that has already been decided, in
// the words the buyer needs rather than a status code.
func checkoutDecisionMessage(session store.CheckoutSession) string {
	switch session.State {
	case store.CheckoutVerified:
		return "This payment was already verified."
	case store.CheckoutReview:
		return "This payment is waiting for the merchant to review it."
	case store.CheckoutFailed:
		return "This checkout was already closed. Ask the merchant for a new link."
	default:
		return "This checkout has already been decided."
	}
}

// checkoutSessionFromToken resolves the token and applies expiry, writing the
// error response itself when the link cannot be used.
func (s *Server) checkoutSessionFromToken(w http.ResponseWriter, r *http.Request) (store.CheckoutSession, bool) {
	token := r.PathValue("token")
	if len(token) < 16 || len(token) > 128 {
		writeError(w, http.StatusNotFound, "this checkout link is not valid")
		return store.CheckoutSession{}, false
	}
	session, err := s.store.CheckoutSessionByToken(r.Context(), crypto.SHA256(token))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "this checkout link is not valid")
		return store.CheckoutSession{}, false
	}
	if err != nil {
		s.internalError(w, err)
		return store.CheckoutSession{}, false
	}
	// A link that ran out of time answers a read and a submit the same way: one
	// place decides expiry, so the page and the buyer always hear the same words.
	if session.State == store.CheckoutExpired || session.Expired(time.Now()) {
		if err := s.store.ExpireCheckoutSession(r.Context(), session.ID); err != nil {
			log.Printf("expire checkout session: %v", err)
		}
		session.State = store.CheckoutExpired
		writeError(w, http.StatusGone, checkoutExpiredMessage(session))
		return store.CheckoutSession{}, false
	}
	return session, true
}

// checkoutExpiredMessage names the merchant, because "ask for a new link" is
// useless advice if the buyer does not know who to ask.
func checkoutExpiredMessage(session store.CheckoutSession) string {
	if name := session.MerchantDisplayName(); name != "" {
		return "this checkout link has expired. Ask " + name + " for a new one"
	}
	return "this checkout link has expired. Ask the merchant for a new one"
}

func (s *Server) checkoutResponse(r *http.Request, session store.CheckoutSession) checkoutSessionResponse {
	providers := s.checkoutProviders(r)
	return checkoutSessionResponse{
		Session:    s.checkoutView(r, session, providers),
		Providers:  providers,
		ServerTime: time.Now().UTC(),
	}
}

// checkoutView builds the buyer-facing view. The masked payer comes from the
// transaction, so even the buyer sees their own number masked. `providers` is
// the already-read catalog when the caller has one, so a request reads it once.
func (s *Server) checkoutView(r *http.Request, session store.CheckoutSession, providers []checkoutProviderView) checkoutSessionView {
	view := checkoutSessionView{
		Reference:       checkoutReference(session.ID),
		OrderID:         session.OrderID,
		AmountPaisa:     session.ExpectedAmountPaisa,
		State:           session.State,
		Result:          session.Result,
		Provider:        session.Provider,
		ProviderName:    session.Provider,
		TrxID:           session.TrxID,
		Merchant:        session.MerchantDisplayName(),
		MerchantPhone:   session.MerchantPhone,
		MerchantLogo:    session.MerchantLogo,
		MerchantAddress: session.MerchantAddress,
		MerchantWebsite: session.MerchantWebsite,
		CreatedAt:       session.CreatedAt,
		ExpiresAt:       session.ExpiresAt,
		CompletedAt:     session.CompletedAt,
	}
	for _, provider := range providers {
		if provider.Provider == session.Provider {
			view.ProviderName = provider.DisplayName
		}
	}
	if session.TransactionID != nil && *session.TransactionID != "" {
		transaction, err := s.store.GetTransaction(r.Context(), session.MerchantID, *session.TransactionID)
		// Only a real number is masked: MaskNumber of an empty value would put a
		// meaningless **** on the receipt.
		if err == nil && transaction.SenderNumber != "" {
			view.Payer = fraud.MaskNumber(transaction.SenderNumber)
		}
	}
	return view
}

// checkoutProviders lists the providers a buyer may choose from: the enabled
// entries of the platform catalog, which is also where the display names live.
func (s *Server) checkoutProviders(r *http.Request) []checkoutProviderView {
	providers, err := s.store.ListProviders(r.Context())
	if err != nil {
		log.Printf("list providers for checkout: %v", err)
		return []checkoutProviderView{}
	}
	views := []checkoutProviderView{}
	for _, provider := range providers {
		if !provider.Enabled {
			continue
		}
		views = append(views, checkoutProviderView{Provider: provider.Provider, DisplayName: provider.DisplayName})
	}
	return views
}

// checkoutReference is the short handle a buyer and a merchant can both quote.
// It is derived from the session id, which is opaque and never guessed.
func checkoutReference(id string) string {
	if len(id) < 8 {
		return strings.ToUpper(id)
	}
	return "PLX-" + strings.ToUpper(id[:8])
}
