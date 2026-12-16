package device

import (
	"testing"
	"time"

	"swippay/server/internal/crypto"
)

func TestSigningString(t *testing.T) {
	got := SigningString("post", "/v1/device/heartbeat", "1700000000", "nonce-1234567890", []byte(`{}`))
	want := "POST\n/v1/device/heartbeat\n1700000000\nnonce-1234567890\n44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestValidTimestamp(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	if !ValidTimestamp("1700000000", now) {
		t.Fatal("current timestamp rejected")
	}
	if ValidTimestamp("1699999000", now) {
		t.Fatal("stale timestamp accepted")
	}
}

func TestHMACSignature(t *testing.T) {
	secret := []byte("device-secret")
	message := []byte(SigningString("POST", "/v1/device/heartbeat", "1700000000", "nonce-1234567890", []byte(`{}`)))
	signature := crypto.HMACHex(secret, message)
	if !crypto.HMACEqual(signature, secret, message) {
		t.Fatal("signature verification failed")
	}
}
