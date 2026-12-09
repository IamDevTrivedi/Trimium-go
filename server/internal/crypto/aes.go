package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

// EncryptSecret seals plainText with AES-256-GCM and returns base64 of the nonce followed by the ciphertext.
func EncryptSecret(plainText, key string) (string, error) {
	aead, err := newCipher(key)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("crypto: generate nonce: %w", err)
	}

	return base64.StdEncoding.EncodeToString(aead.Seal(nonce, nonce, []byte(plainText), nil)), nil
}

// DecryptSecret opens a value made by EncryptSecret.
func DecryptSecret(encrypted, key string) (string, error) {
	aead, err := newCipher(key)
	if err != nil {
		return "", err
	}

	data, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", fmt.Errorf("crypto: decode encrypted secret: %w", err)
	}
	if len(data) < aead.NonceSize() {
		return "", errors.New("crypto: encrypted secret is too short")
	}

	plainText, err := aead.Open(nil, data[:aead.NonceSize()], data[aead.NonceSize():], nil)
	if err != nil {
		return "", fmt.Errorf("crypto: decrypt secret: %w", err)
	}

	return string(plainText), nil
}

// the key is hashed to the 32 bytes AES-256 needs, so any secret string of the configured minimum length is a valid key
func newCipher(key string) (cipher.AEAD, error) {
	digest := sha256.Sum256([]byte(key))

	block, err := aes.NewCipher(digest[:])
	if err != nil {
		return nil, fmt.Errorf("crypto: create cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: create cipher: %w", err)
	}

	return aead, nil
}
