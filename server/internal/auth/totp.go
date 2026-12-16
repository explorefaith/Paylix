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




const (
	totpDigits      = 6
	totpStepSeconds = 30
	totpSecretBytes = 20
	
	
	totpSkew = 1
)

var (
	
	ErrInvalidTOTPSecret = errors.New("two-factor secret is not valid")
	base32NoPadding      = base32.StdEncoding.WithPadding(base32.NoPadding)
)


func NewTOTPSecret() ([]byte, string, error) {
	secret := make([]byte, totpSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, "", err
	}
	return secret, base32NoPadding.EncodeToString(secret), nil
}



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




func TOTPCodeAt(secret []byte, now time.Time) string {
	return totpCode(secret, now.Unix()/totpStepSeconds)
}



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



func TOTPProvisioningURI(issuer, account, encodedSecret string) string {
	label := issuer + ":" + account
	return "otpauth://totp/" + urlEscape(label) +
		"?secret=" + encodedSecret +
		"&issuer=" + urlEscape(issuer) +
		"&algorithm=SHA1&digits=6&period=30"
}



const recoveryAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"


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




func HashRecoveryCode(code string) []byte {
	normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte(normalized))
	return sum[:]
}

func urlEscape(value string) string {
	return url.QueryEscape(value)
}
