package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Time-based one-time passwords, as every authenticator app expects them by
// default: SHA-1, six digits and a thirty second step. Nothing here is novel, so
// Google Authenticator, Authy, 1Password and the rest all work unchanged.
const (
	totpDigits      = 6
	totpStepSeconds = 30
	totpSecretBytes = 20
	// totpSkew accepts the neighbouring steps too, which absorbs a phone clock
	// that is up to half a minute out.
	totpSkew = 1
)

var (
	// ErrInvalidTOTPSecret is returned for a secret that is not base32.
	ErrInvalidTOTPSecret = errors.New("two-factor secret is not valid")
	base32NoPadding      = base32.StdEncoding.WithPadding(base32.NoPadding)
)

// NewTOTPSecret returns a fresh secret and the base32 form to show the user.
func NewTOTPSecret() ([]byte, string, error) {
	secret := make([]byte, totpSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, "", err
	}
	return secret, base32NoPadding.EncodeToString(secret), nil
}

// DecodeTOTPSecret accepts the base32 form, ignoring spaces and case, so a user
// can paste what their app shows.
func DecodeTOTPSecret(encoded string) ([]byte, error) {
	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(encoded), " ", ""))
	if normalized == "" {
		return nil, ErrInvalidTOTPSecret
	}
	secret, err := base32NoPadding.DecodeString(normalized)
	if err != nil || len(secret) == 0 {
		return nil, ErrInvalidTOTPSecret
	}
	return secret, nil
}

// totpCode returns the code for one step.
func totpCode(secret []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	mac := hmac.New(sha1.New, secret)
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	modulus := uint32(1)
	for i := 0; i < totpDigits; i++ {
		modulus *= 10
	}
	return fmt.Sprintf("%0*d", totpDigits, value%modulus)
}

// TOTPCodeAt returns the code a secret produces at a given time. It is the
// generator that VerifyTOTP matches against, exposed so callers and tests can
// produce the code their own authenticator would show.
func TOTPCodeAt(secret []byte, now time.Time) string {
	return totpCode(secret, now.Unix()/totpStepSeconds)
}

// VerifyTOTP checks a submitted code and returns the step it matched. The caller
// records that step so the same code cannot be used twice inside its window.
func VerifyTOTP(secret []byte, code string, now time.Time) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != totpDigits {
		return 0, false
	}
	current := now.Unix() / totpStepSeconds
	for delta := -totpSkew; delta <= totpSkew; delta++ {
		step := current + int64(delta)
		if step < 0 {
			continue
		}
		expected := totpCode(secret, step)
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

// TOTPProvisioningURI is the otpauth:// URI an authenticator app scans. The
// secret travels in it, so it is shown to the user once and never stored.
func TOTPProvisioningURI(issuer, account, encodedSecret string) string {
	label := issuer + ":" + account
	return "otpauth://totp/" + urlEscape(label) +
		"?secret=" + encodedSecret +
		"&issuer=" + urlEscape(issuer) +
		"&algorithm=SHA1&digits=6&period=30"
}

// recoveryAlphabet avoids characters that are easy to misread when a code is
// written down or read aloud.
const recoveryAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

// NewRecoveryCodes returns codes to show once and the SHA-256 hashes to store.
func NewRecoveryCodes(count int) ([]string, [][]byte, error) {
	codes := make([]string, 0, count)
	hashes := make([][]byte, 0, count)
	for i := 0; i < count; i++ {
		raw := make([]byte, 10)
		if _, err := rand.Read(raw); err != nil {
			return nil, nil, err
		}
		var builder strings.Builder
		for j, b := range raw {
			if j == 5 {
				builder.WriteByte('-')
			}
			builder.WriteByte(recoveryAlphabet[int(b)%len(recoveryAlphabet)])
		}
		code := builder.String()
		codes = append(codes, code)
		hashes = append(hashes, HashRecoveryCode(code))
	}
	return codes, hashes, nil
}

// HashRecoveryCode normalises and hashes a recovery code. Recovery codes are
// high-entropy and single use, so a plain SHA-256 is enough; there is no
// dictionary to attack.
func HashRecoveryCode(code string) []byte {
	normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte(normalized))
	return sum[:]
}

func urlEscape(value string) string {
	return url.QueryEscape(value)
}
