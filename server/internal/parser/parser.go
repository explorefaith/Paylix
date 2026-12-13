// Package parser extracts payment facts from provider SMS.
//
// Each provider has its own parser. A single generic pattern set is deliberately
// avoided: bKash, Nagad and Rocket differ in wording, TrxID shape and timestamp
// layout, and a shape that one provider uses must not be accepted for another.
//
// Every pattern here is UNCONFIRMED. No real, anonymised provider message has
// been available to test against, so no message may be treated as proof of
// payment until the operator has confirmed the parser against real samples.
package parser

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotReceived      = errors.New("not a received payment message")
	ErrSensitive        = errors.New("otp or pin message")
	ErrUnrecognized     = errors.New("unrecognized message")
	ErrUnknownProvider  = errors.New("unknown provider")
	ErrAmountOutOfRange = errors.New("amount is outside the configured range")
)

// TimestampSource records where OccurredAt came from, so a consumer can tell an
// observed message time from the phone's receive time.
const (
	TimestampFromMessage  = "message"
	TimestampFromReceived = "received"
)

// dhakaOffset is the offset of Bangladesh Standard Time. Provider messages state
// their time in local time, with no offset, so it has to be applied explicitly.
var dhakaOffset = 6 * time.Hour

var sensitivePattern = regexp.MustCompile(`(?i)\b(otp|pin|one[- ]time|verification code|passcode|password)\b`)

type providerParser struct {
	key          string
	received     *regexp.Regexp
	amountAfter  *regexp.Regexp
	amountBefore *regexp.Regexp
	sender       *regexp.Regexp
	trxID        *regexp.Regexp
	trxIDShape   *regexp.Regexp
	reference    *regexp.Regexp
	timestamps   []*regexp.Regexp
}

var (
	receivedWords  = regexp.MustCompile(`(?i)\b(received|credited|deposited)\b|জমা`)
	senderAnywhere = regexp.MustCompile(`(?i)\bfrom\s+(\+?[0-9][0-9 ]{9,15})`)
	// A currency marker is required. Without it, "received from 01700000000"
	// would read the payer's phone number as the amount.
	amountAfterAny  = regexp.MustCompile(`(?i)\b(?:received|credited|deposited)\b[^0-9৳]{0,24}(?:tk|bdt|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)`)
	amountBeforeAny = regexp.MustCompile(`(?i)(?:tk|bdt|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)\s+(?:has been\s+|was\s+|is\s+)?(?:received|credited|deposited)`)
	// The reference tail stops at the first sentence terminator, so
	// "Reference: order-8. Your new balance is ..." yields "order-8".
	referenceTail = regexp.MustCompile(`(?i)\b(?:ref(?:erence)?|remarks?|note)\b\s*[:#-]?\s*([^.!?;\n]{1,80})`)
	// Provider messages carry their time as "at 10/12/2026 13:15" or
	// "on 10-12-2026 13:15".
	timestampPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(?:at|on)\s+(\d{2}[/-]\d{2}[/-]\d{4}\s+\d{2}:\d{2})`),
		regexp.MustCompile(`(?i)\b(?:at|on)\s+(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2})`),
		regexp.MustCompile(`(\d{2}/\d{2}/\d{4}\s+\d{2}:\d{2})`),
	}
	timestampLayouts = []string{"02/01/2006 15:04", "02-01-2006 15:04", "2006-01-02 15:04"}
)

// referenceStopWords end a reference that runs on without a sentence terminator,
// so trailing boilerplate is not read as part of the reference.
var referenceStopWords = map[string]bool{
	"fee": true, "balance": true, "bal": true, "trx": true, "trxid": true,
	"txn": true, "txnid": true, "transaction": true, "your": true, "you": true,
	"this": true, "thank": true, "for": true, "using": true, "new": true,
	"amount": true, "at": true, "on": true, "from": true, "to": true,
	"sent": true, "bdt": true, "tk": true, "fake": true, "test": true,
	"data": true, "only": true, "message": true, "sample": true, "is": true,
}

var providers = map[string]providerParser{
	// bKash: "You have received Tk 4,060.00 from 01779469204. Ref leh gorib.
	// Fee Tk 0.00. Balance Tk 4,074.73. TrxID DLA7MUXGRT at 10/12/2026 13:15"
	"bkash": {
		key:          "bkash",
		received:     receivedWords,
		amountAfter:  amountAfterAny,
		amountBefore: amountBeforeAny,
		sender:       senderAnywhere,
		trxID:        regexp.MustCompile(`(?i)\b(?:trx\s*id|trxid)\s*[:#-]?\s*([A-Za-z0-9]{8,20})`),
		// bKash transaction IDs are uppercase letters and digits.
		trxIDShape: regexp.MustCompile(`^[A-Z0-9]{8,20}$`),
		reference:  referenceTail,
		timestamps: timestampPatterns,
	},
	// Nagad: "Money Received. Tk 500.00 from 01812345678. TxnID: 6A7B8C9D."
	"nagad": {
		key:          "nagad",
		received:     receivedWords,
		amountAfter:  amountAfterAny,
		amountBefore: amountBeforeAny,
		sender:       senderAnywhere,
		trxID:        regexp.MustCompile(`(?i)\b(?:txn\s*id|txnid|trx\s*id|transaction\s*id)\s*[:#-]?\s*([A-Za-z0-9]{6,24})`),
		trxIDShape:   regexp.MustCompile(`^[A-Z0-9]{6,24}$`),
		reference:    referenceTail,
		timestamps:   timestampPatterns,
	},
	// Rocket (DBBL): "You have received Tk 1,000.00 from 01711111111.
	// TxnID: 1234ABCD. Reference: order-9."
	"rocket": {
		key:          "rocket",
		received:     receivedWords,
		amountAfter:  amountAfterAny,
		amountBefore: amountBeforeAny,
		sender:       senderAnywhere,
		trxID:        regexp.MustCompile(`(?i)\b(?:txn\s*id|txnid|trx\s*id|transaction\s*id)\s*[:#-]?\s*([A-Za-z0-9]{6,24})`),
		trxIDShape:   regexp.MustCompile(`^[A-Z0-9]{6,24}$`),
		reference:    referenceTail,
		timestamps:   timestampPatterns,
	},
}

// SupportedProviders lists the providers that have a parser.
func SupportedProviders() []string {
	return []string{"bkash", "nagad", "rocket"}
}

// IsSupported reports whether a parser exists for the provider.
func IsSupported(provider string) bool {
	_, ok := providers[strings.ToLower(strings.TrimSpace(provider))]
	return ok
}

type Extracted struct {
	AmountPaisa     int64
	TrxID           string
	SenderNumber    string
	Reference       string
	OccurredAt      time.Time
	TimestampSource string
}

// Parse extracts payment facts using the provider's own parser. provider and
// body must already be trimmed by the caller.
func Parse(provider, body string, receivedAt time.Time) (Extracted, error) {
	patterns, ok := providers[strings.ToLower(strings.TrimSpace(provider))]
	if !ok {
		return Extracted{}, ErrUnknownProvider
	}
	if sensitivePattern.MatchString(body) {
		return Extracted{}, ErrSensitive
	}
	if !patterns.received.MatchString(body) {
		return Extracted{}, ErrNotReceived
	}
	amountMatch := patterns.amountAfter.FindStringSubmatch(body)
	if len(amountMatch) < 2 {
		amountMatch = patterns.amountBefore.FindStringSubmatch(body)
	}
	senderMatch := patterns.sender.FindStringSubmatch(body)
	trxMatch := patterns.trxID.FindStringSubmatch(body)
	if len(amountMatch) < 2 || len(senderMatch) < 2 || len(trxMatch) < 2 {
		return Extracted{}, ErrUnrecognized
	}
	amount, err := parsePaisa(amountMatch[1])
	if err != nil {
		return Extracted{}, ErrUnrecognized
	}
	sender := digitsOnly(senderMatch[1])
	if len(sender) < 11 || len(sender) > 15 {
		return Extracted{}, ErrUnrecognized
	}
	trxID := strings.ToUpper(strings.TrimSpace(trxMatch[1]))
	if !patterns.trxIDShape.MatchString(trxID) {
		return Extracted{}, ErrUnrecognized
	}
	result := Extracted{
		AmountPaisa:     amount,
		TrxID:           trxID,
		SenderNumber:    sender,
		OccurredAt:      receivedAt.UTC(),
		TimestampSource: TimestampFromReceived,
	}
	if reference := patterns.reference.FindStringSubmatch(body); len(reference) == 2 {
		result.Reference = extractReference(reference[1])
	}
	if occurredAt, ok := messageTime(patterns, body, receivedAt); ok {
		result.OccurredAt = occurredAt
		result.TimestampSource = TimestampFromMessage
	}
	return result, nil
}

// extractReference cleans up the tail captured after a reference marker. It
// keeps at most four words and stops at the first boilerplate word, so a
// reference like "order-8" does not absorb the rest of the message.
func extractReference(tail string) string {
	fields := strings.Fields(tail)
	kept := make([]string, 0, 4)
	for _, field := range fields {
		if len(kept) == 4 {
			break
		}
		cleaned := strings.Trim(field, ".,;:!?\"'()[]")
		if cleaned == "" {
			break
		}
		if referenceStopWords[strings.ToLower(cleaned)] {
			break
		}
		kept = append(kept, cleaned)
	}
	return strings.Join(kept, " ")
}

// messageTime reads the transaction time out of the message. A time that is
// implausible (well in the future, or older than the accepted window) is
// rejected so the phone's receive time is used instead.
func messageTime(patterns providerParser, body string, receivedAt time.Time) (time.Time, bool) {
	for _, pattern := range patterns.timestamps {
		match := pattern.FindStringSubmatch(body)
		if len(match) < 2 {
			continue
		}
		value := strings.TrimSpace(match[1])
		for _, layout := range timestampLayouts {
			parsed, err := time.ParseInLocation(layout, value, time.FixedZone("BST", int(dhakaOffset.Seconds())))
			if err != nil {
				continue
			}
			utc := parsed.UTC()
			if utc.After(receivedAt.Add(24*time.Hour)) || utc.Before(receivedAt.AddDate(0, 0, -30)) {
				return time.Time{}, false
			}
			return utc, true
		}
	}
	return time.Time{}, false
}

// ValidateAmount checks a parsed amount against the provider's configured range.
func ValidateAmount(amountPaisa, minPaisa, maxPaisa int64) error {
	if amountPaisa <= 0 {
		return ErrAmountOutOfRange
	}
	if minPaisa > 0 && amountPaisa < minPaisa {
		return ErrAmountOutOfRange
	}
	if maxPaisa > 0 && amountPaisa > maxPaisa {
		return ErrAmountOutOfRange
	}
	return nil
}

// MaskPayerNumber keeps enough of a payer number to recognise it without
// storing the whole number.
func MaskPayerNumber(value string) string {
	digits := digitsOnly(value)
	if len(digits) <= 4 {
		return "****"
	}
	return digits[:4] + strings.Repeat("*", len(digits)-6) + digits[len(digits)-2:]
}

func parsePaisa(value string) (int64, error) {
	value = strings.ReplaceAll(value, ",", "")
	parts := strings.SplitN(value, ".", 2)
	taka, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || taka < 0 || taka > 100_000_000 {
		return 0, ErrUnrecognized
	}
	var paisa int64
	if len(parts) == 2 {
		cents := parts[1]
		if len(cents) == 1 {
			cents += "0"
		}
		paisa, err = strconv.ParseInt(cents, 10, 64)
		if err != nil {
			return 0, ErrUnrecognized
		}
	}
	total := taka*100 + paisa
	if total <= 0 {
		return 0, ErrUnrecognized
	}
	return total, nil
}

func digitsOnly(value string) string {
	var builder strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
