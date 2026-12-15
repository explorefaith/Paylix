package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonTime    = 2
	argonMemory  = 64 * 1024
	argonThreads = 2
	argonKeyLen  = 32
	argonSaltLen = 16
)

var ErrInvalidCiphertext = errors.New("invalid ciphertext")

// Encryptor holds the current encryption key first and any previous key after
// it. New values are always written with the current key; Decrypt tries each
// key in turn, which is what lets a key be rotated without downtime.
type Encryptor struct {
	aeads []cipher.AEAD
}

func NewEncryptor(key []byte, previous ...[]byte) (*Encryptor, error) {
	current, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	encryptor := &Encryptor{aeads: []cipher.AEAD{current}}
	for _, oldKey := range previous {
		if len(oldKey) == 0 {
			continue
		}
		old, err := newAEAD(oldKey)
		if err != nil {
			return nil, fmt.Errorf("create previous aes cipher: %w", err)
		}
		encryptor.aeads = append(encryptor.aeads, old)
	}
	return encryptor, nil
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create aes cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	return aead, nil
}

func (e *Encryptor) Encrypt(plaintext, context []byte) ([]byte, error) {
	aead := e.aeads[0]
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("create nonce: %w", err)
	}
	return aead.Seal(nonce, nonce, plaintext, context), nil
}

func (e *Encryptor) Decrypt(ciphertext, context []byte) ([]byte, error) {
	for _, aead := range e.aeads {
		nonceSize := aead.NonceSize()
		if len(ciphertext) < nonceSize+aead.Overhead() {
			continue
		}
		plaintext, err := aead.Open(nil, ciphertext[:nonceSize], ciphertext[nonceSize:], context)
		if err == nil {
			return plaintext, nil
		}
	}
	return nil, ErrInvalidCiphertext
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("create salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash)), nil
}

func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	var memory uint32
	var iterations uint32
	var threads uint8
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads)
	if err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(expected)))
	return subtle.ConstantTimeCompare(expected, actual) == 1
}

func RandomToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", fmt.Errorf("create random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func SHA256(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

func HMACHex(key []byte, message []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	return fmt.Sprintf("%x", mac.Sum(nil))
}

// HashedIdentifier derives a keyed, stable hash for a sensitive identifier such
// as a payer phone number. The master key is the HMAC key, so a database dump
// alone cannot be brute forced back to the small space of phone numbers, and
// the same number hashes differently under each scope (merchant).
func HashedIdentifier(key []byte, scope, value string) string {
	return HMACHex(key, []byte("identifier:"+scope+":"+value))
}

func HMACEqual(expectedHex string, key []byte, message []byte) bool {
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	expected := []byte(strings.ToLower(expectedHex))
	return hmac.Equal(expected, []byte(fmt.Sprintf("%x", mac.Sum(nil))))
}
