package crypto

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func RandomDigits(length int) (string, error) {
	result := make([]byte, length)
	for i := range result {
		value, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", fmt.Errorf("create random digits: %w", err)
		}
		result[i] = byte('0' + value.Int64())
	}
	return string(result), nil
}
