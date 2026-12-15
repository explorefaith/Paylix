package crypto

import (
	"errors"
	"testing"
)

func TestEncryptorKeyringDecryptsWithTheOldKey(t *testing.T) {
	oldKey := []byte("0123456789abcdef0123456789abcdef")
	newKey := []byte("fedcba9876543210fedcba9876543210")
	context := []byte("device-secret")

	oldEncryptor, err := NewEncryptor(oldKey)
	if err != nil {
		t.Fatal(err)
	}
	fromOld, err := oldEncryptor.Encrypt([]byte("written before rotation"), context)
	if err != nil {
		t.Fatal(err)
	}

	ring, err := NewEncryptor(newKey, oldKey)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := ring.Decrypt(fromOld, context)
	if err != nil || string(plaintext) != "written before rotation" {
		t.Fatalf("reading an old value through the keyring: %q, %v", plaintext, err)
	}

	// New writes use the current key only.
	fromRing, err := ring.Encrypt([]byte("written after rotation"), context)
	if err != nil {
		t.Fatal(err)
	}
	newOnly, err := NewEncryptor(newKey)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err = newOnly.Decrypt(fromRing, context)
	if err != nil || string(plaintext) != "written after rotation" {
		t.Fatalf("reading a new value with the new key: %q, %v", plaintext, err)
	}
	if _, err := oldEncryptor.Decrypt(fromRing, context); !errors.Is(err, ErrInvalidCiphertext) {
		t.Fatalf("the old key should not open a value written by the keyring: %v", err)
	}

	// A wrong key and a wrong context are both refused.
	wrongKey, err := NewEncryptor([]byte("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wrongKey.Decrypt(fromOld, context); !errors.Is(err, ErrInvalidCiphertext) {
		t.Fatalf("wrong key: %v", err)
	}
	if _, err := ring.Decrypt(fromOld, []byte("webhook-secret")); !errors.Is(err, ErrInvalidCiphertext) {
		t.Fatalf("wrong context: %v", err)
	}
}
