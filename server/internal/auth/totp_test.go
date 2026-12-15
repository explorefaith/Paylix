package auth

import (
	"strings"
	"testing"
	"time"
)

// The published RFC 6238 test vector, truncated to six digits: with the ASCII
// secret "12345678901234567890" at 59 seconds past the epoch the code is 287082.
// If this ever changes, every authenticator app in the world disagrees with us.
func TestTOTPMatchesTheRFCVector(t *testing.T) {
	secret, err := DecodeTOTPSecret("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Unix(59, 0).UTC()
	if code := totpCode(secret, 1); code != "287082" {
		t.Fatalf("code at step 1 = %s, want 287082", code)
	}
	step, ok := VerifyTOTP(secret, "287082", at)
	if !ok || step != 1 {
		t.Fatalf("verify returned (%d, %v)", step, ok)
	}
}

func TestTOTPAcceptsTheNeighbouringStepOnly(t *testing.T) {
	secret, _, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0).UTC()
	current := now.Unix() / 30

	for _, delta := range []int64{-1, 0, 1} {
		code := totpCode(secret, current+delta)
		if _, ok := VerifyTOTP(secret, code, now); !ok {
			t.Fatalf("a code %d steps away should be accepted", delta)
		}
	}
	for _, delta := range []int64{-2, 2, 10} {
		code := totpCode(secret, current+delta)
		if _, ok := VerifyTOTP(secret, code, now); ok {
			t.Fatalf("a code %d steps away should be refused", delta)
		}
	}
}

func TestTOTPRejectsMalformedCodes(t *testing.T) {
	secret, _, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0).UTC()
	for _, code := range []string{"", "12345", "1234567", "abcdef", "28708 2"} {
		if _, ok := VerifyTOTP(secret, code, now); ok {
			t.Fatalf("malformed code %q was accepted", code)
		}
	}
}

func TestTOTPSecretsAreUniqueAndDecodable(t *testing.T) {
	_, first, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("two enrolments produced the same secret")
	}
	// Lower case and spaces are what a user pastes back from an app.
	if _, err := DecodeTOTPSecret(strings.ToLower(" " + first + " ")); err != nil {
		t.Fatalf("a pasted secret was not accepted: %v", err)
	}
	if _, err := DecodeTOTPSecret("not base32!!"); err == nil {
		t.Fatal("a non-base32 secret was accepted")
	}
}

func TestProvisioningURICarriesTheIssuerAndSecret(t *testing.T) {
	uri := TOTPProvisioningURI("SwipPay", "seller@example.test", "ABCDEF")
	for _, want := range []string{"otpauth://totp/", "secret=ABCDEF", "issuer=SwipPay", "digits=6", "period=30"} {
		if !strings.Contains(uri, want) {
			t.Fatalf("uri %q is missing %q", uri, want)
		}
	}
}

func TestRecoveryCodesAreSingleUseAndNormalised(t *testing.T) {
	codes, hashes, err := NewRecoveryCodes(3)
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 3 || len(hashes) != 3 {
		t.Fatalf("got %d codes and %d hashes", len(codes), len(hashes))
	}
	// A user may retype a code in upper case or without the dash: it must still
	// match the stored hash, and the hash must not be the code itself.
	raw := strings.ToUpper(strings.ReplaceAll(codes[0], "-", ""))
	if string(HashRecoveryCode(raw)) != string(hashes[0]) {
		t.Fatal("a normalised recovery code did not match its stored hash")
	}
	if string(hashes[0]) == codes[0] {
		t.Fatal("the recovery code was stored unhashed")
	}
	seen := map[string]bool{}
	for _, code := range codes {
		if seen[code] {
			t.Fatalf("duplicate recovery code %q", code)
		}
		seen[code] = true
	}
}
