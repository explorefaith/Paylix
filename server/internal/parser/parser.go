package parser

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotReceived  = errors.New("not a received payment message")
	ErrSensitive    = errors.New("otp or pin message")
	ErrUnrecognized = errors.New("unrecognized message")
)

var sensitivePattern = regexp.MustCompile(`(?i)\b(otp|pin|one[- ]time|verification code|passcode|password)\b`)

var receivePattern = regexp.MustCompile(`(?i)\b(received|credited|deposited)\b|জমা`)

type providerPatterns struct {
	amountAfter  *regexp.Regexp
	amountBefore *regexp.Regexp
	sender       *regexp.Regexp
	trxID        *regexp.Regexp
	reference    *regexp.Regexp
}

var providers = map[string]providerPatterns{
	"bkash": {
		amountAfter:  regexp.MustCompile(`(?i)\b(?:received|credited|deposited)\s+(?:tk|bdt|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)`),
		amountBefore: regexp.MustCompile(`(?i)(?:tk|bdt|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)\s+(?:has been\s+|was\s+)?(?:received|credited|deposited)`),
		sender:       regexp.MustCompile(`(?i)\bfrom\s+(\+?[0-9][0-9 ]{9,15})`),
		trxID:        regexp.MustCompile(`(?i)\b(?:trx\s*id|trxid|transaction\s*id)\s*[:#-]?\s*([a-z0-9]{8,20})`),
		reference:    regexp.MustCompile(`(?i)\b(?:ref|reference)\s*[:#-]\s*([a-z0-9._/-]{1,64})`),
	},
	"nagad": {
		amountAfter:  regexp.MustCompile(`(?i)\b(?:received|credited|deposited)\s+(?:tk|bdt|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)`),
		amountBefore: regexp.MustCompile(`(?i)(?:tk|bdt|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)\s+(?:has been\s+|was\s+)?(?:received|credited|deposited)`),
		sender:       regexp.MustCompile(`(?i)\bfrom\s+(\+?[0-9][0-9 ]{9,15})`),
		trxID:        regexp.MustCompile(`(?i)\b(?:trx\s*id|trxid|txn\s*id|transaction\s*id)\s*[:#-]?\s*([a-z0-9]{8,20})`),
		reference:    regexp.MustCompile(`(?i)\b(?:ref|reference)\s*[:#-]\s*([a-z0-9._/-]{1,64})`),
	},
}

type Extracted struct {
	AmountPaisa  int64
	TrxID        string
	SenderNumber string
	Reference    string
	OccurredAt   time.Time
}

func Parse(provider, body string, receivedAt time.Time) (Extracted, error) {
	if sensitivePattern.MatchString(body) {
		return Extracted{}, ErrSensitive
	}
	if !receivePattern.MatchString(body) {
		return Extracted{}, ErrNotReceived
	}
	patterns, ok := providers[strings.ToLower(provider)]
	if !ok {
		return Extracted{}, ErrUnrecognized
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
	result := Extracted{
		AmountPaisa:  amount,
		TrxID:        strings.ToUpper(trxMatch[1]),
		SenderNumber: sender,
		OccurredAt:   receivedAt.UTC(),
	}
	if reference := patterns.reference.FindStringSubmatch(body); len(reference) == 2 {
		result.Reference = strings.TrimRight(reference[1], ".,;:")
	}
	return result, nil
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
