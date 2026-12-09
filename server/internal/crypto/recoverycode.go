package crypto

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const recoveryCodeCharset = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// NewRecoveryCode returns a random code of the given length, built from an alphabet without 0, O, 1, I and L.
func NewRecoveryCode(length int) (string, error) {
	base := big.NewInt(int64(len(recoveryCodeCharset)))
	code := make([]byte, length)

	for i := range code {
		n, err := rand.Int(rand.Reader, base)
		if err != nil {
			return "", fmt.Errorf("crypto: generate recovery code: %w", err)
		}
		code[i] = recoveryCodeCharset[n.Int64()]
	}

	return string(code), nil
}
