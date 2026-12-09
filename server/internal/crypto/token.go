package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// NewToken returns byteLength random bytes as an unpadded URL-safe base64 string.
func NewToken(byteLength int) (string, error) {
	buf := make([]byte, byteLength)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("crypto: generate random token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}
