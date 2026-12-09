package crypto

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncryptRoundTrip(t *testing.T) {
	encryptor, err := NewEncryptor(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	plaintext := []byte("You have received Tk 10.00")
	sealed, err := encryptor.Encrypt(plaintext, []byte("message:one"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plaintext) {
		t.Fatal("ciphertext contains plaintext")
	}
	opened, err := encryptor.Decrypt(sealed, []byte("message:one"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opened, plaintext) {
		t.Fatal("round trip mismatch")
	}
	if _, err := encryptor.Decrypt(sealed, []byte("message:two")); err == nil {
		t.Fatal("wrong context accepted")
	}
}

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("a long correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}
	if !VerifyPassword("a long correct horse battery", hash) {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword("wrong password", hash) {
		t.Fatal("wrong password accepted")
	}
}

func TestHMACEqual(t *testing.T) {
	key := []byte("secret")
	signature := HMACHex(key, []byte("payload"))
	if !HMACEqual(signature, key, []byte("payload")) {
		t.Fatal("valid signature rejected")
	}
	if HMACEqual(signature, key, []byte("other")) {
		t.Fatal("invalid signature accepted")
	}
}
