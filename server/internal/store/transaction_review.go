package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

var (
	
	
	ErrInvalidTransition = errors.New("invalid transaction state transition")
	
	
	ErrDuplicateCannotApprove = errors.New("duplicate transaction cannot be approved")
)


type TransactionReviewInput struct {
	Decision              string
	Note                  string
	VerificationReference string
	Actor                 string
	ActorEmail            string
}





func (s *Store) ReviewTransaction(ctx context.Context, merchantID, transactionID string, input TransactionReviewInput) (Transaction, error) {
	decision := strings.ToLower(strings.TrimSpace(input.Decision))
	note := strings.TrimSpace(input.Note)
	verificationRef := strings.TrimSpace(input.VerificationReference)
	actor := strings.TrimSpace(input.Actor)
	if actor == "" {
		actor = merchantID
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var state, trxID string
	err = tx.QueryRow(ctx,
		`SELECT state, trx_id FROM transactions WHERE id = $1 AND merchant_id = $2 FOR UPDATE`,
		transactionID, merchantID).Scan(&state, &trxID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	if err != nil {
		return Transaction{}, err
	}
	previousState := state
	newState := state
	action := ""

	switch decision {
	case "start_review":
		switch previousState {
		case StatePending, StateSMSReceived, StateValidationPending, StateProvisionalMatch, StateFraudSuspected:
			newState = StateUnderReview
		default:
			return Transaction{}, ErrInvalidTransition
		}
		action = "transaction.review.started"
		if _, err := tx.Exec(ctx,
			`UPDATE transactions SET state = $2, review_note = COALESCE(NULLIF($3, ''), review_note), updated_at = now()
			 WHERE id = $1 AND merchant_id = $4`,
			transactionID, newState, note, merchantID); err != nil {
			return Transaction{}, err
		}
	case "approve":
		if previousState != StateUnderReview {
			return Transaction{}, ErrInvalidTransition
		}
		var duplicate bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM fraud_events
			 WHERE merchant_id = $1 AND transaction_id = $2 AND kind = 'duplicate_transaction')`,
			merchantID, transactionID).Scan(&duplicate); err != nil {
			return Transaction{}, err
		}
		if duplicate {
			return Transaction{}, ErrDuplicateCannotApprove
		}
		newState = StateVerified
		action = "transaction.review.approved"
		if _, err := tx.Exec(ctx,
			`UPDATE transactions SET state = $2, reviewed_at = now(), review_note = NULLIF($3, ''),
			   review_verification_ref = NULLIF($4, ''), verified_by = $5, updated_at = now()
			 WHERE id = $1 AND merchant_id = $6`,
			transactionID, newState, note, verificationRef, actor, merchantID); err != nil {
			return Transaction{}, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE payment_orders SET state = $2, reviewed_at = now(), review_note = NULLIF($3, ''),
			   review_verification_ref = NULLIF($4, ''), updated_at = now()
			 WHERE merchant_id = $1 AND matched_transaction_id = $5 AND state NOT IN ('VERIFIED', 'REJECTED')`,
			merchantID, newState, note, verificationRef, transactionID); err != nil {
			return Transaction{}, err
		}
	case "reject":
		if previousState != StateUnderReview {
			return Transaction{}, ErrInvalidTransition
		}
		newState = StateRejected
		action = "transaction.review.rejected"
		if _, err := tx.Exec(ctx,
			`UPDATE transactions SET state = $2, reviewed_at = now(), review_note = NULLIF($3, ''),
			   review_verification_ref = NULL, verified_by = NULL, updated_at = now()
			 WHERE id = $1 AND merchant_id = $4`,
			transactionID, newState, note, merchantID); err != nil {
			return Transaction{}, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE payment_orders SET state = $2, reviewed_at = now(), review_note = NULLIF($3, ''),
			   review_verification_ref = NULL, updated_at = now()
			 WHERE merchant_id = $1 AND matched_transaction_id = $4 AND state NOT IN ('VERIFIED', 'REJECTED')`,
			merchantID, newState, note, transactionID); err != nil {
			return Transaction{}, err
		}
	case "note":
		action = "transaction.note_added"
		
		
		
		
		if _, err := tx.Exec(ctx,
			`UPDATE transactions SET updated_at = now() WHERE id = $1 AND merchant_id = $2`,
			transactionID, merchantID); err != nil {
			return Transaction{}, err
		}
	default:
		return Transaction{}, ErrInvalidTransition
	}

	detail := map[string]any{
		"decision":       decision,
		"previous_state": previousState,
		"new_state":      newState,
		"reason":         note,
		"trx_id":         trxID,
	}
	if verificationRef != "" {
		detail["verification_reference"] = verificationRef
	}
	if input.ActorEmail != "" {
		detail["actor_email"] = input.ActorEmail
	}
	encoded, err := json.Marshal(detail)
	if err != nil {
		return Transaction{}, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (merchant_id, actor_type, actor_id, action, subject_type, subject_id, detail)
		 VALUES ($1, 'user', $2, $3, 'transaction', $4, $5::jsonb)`,
		merchantID, actor, action, transactionID, string(encoded)); err != nil {
		return Transaction{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Transaction{}, err
	}
	return s.GetTransaction(ctx, merchantID, transactionID)
}
