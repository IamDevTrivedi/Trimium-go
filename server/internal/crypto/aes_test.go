package crypto

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestEncryptDecryptSecret_RoundTrip(t *testing.T) {
	const key = "0123456789abcdef0123456789abcdef"

	tests := []struct {
		name      string
		plainText string
	}{
		{name: "empty", plainText: ""},
		{name: "short", plainText: "hello"},
		{name: "unicode", plainText: "héllo 世界 🔐"},
		{name: "long", plainText: strings.Repeat("secret-payload-", 200)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := EncryptSecret(tt.plainText, key)
			if err != nil {
				t.Fatalf("EncryptSecret failed: %v", err)
			}

			got, err := DecryptSecret(encrypted, key)
			if err != nil {
				t.Fatalf("DecryptSecret failed: %v", err)
			}
			if got != tt.plainText {
				t.Errorf("expected %q, got %q", tt.plainText, got)
			}
		})
	}
}

func TestEncryptSecret_Output(t *testing.T) {
	const (
		key       = "0123456789abcdef0123456789abcdef"
		plainText = "JBSWY3DPEHPK3PXP"
		nonceSize = 12
		tagSize   = 16
	)

	first, err := EncryptSecret(plainText, key)
	if err != nil {
		t.Fatalf("first EncryptSecret failed: %v", err)
	}
	second, err := EncryptSecret(plainText, key)
	if err != nil {
		t.Fatalf("second EncryptSecret failed: %v", err)
	}

	raw, err := base64.StdEncoding.DecodeString(first)
	if err != nil {
		t.Fatalf("expected valid standard base64, got error: %v", err)
	}
	if want := nonceSize + len(plainText) + tagSize; len(raw) != want {
		t.Errorf("expected decoded length %d, got %d", want, len(raw))
	}
	if first == second {
		t.Error("expected two encryptions of the same plaintext to differ")
	}
}

func TestDecryptSecret_Errors(t *testing.T) {
	const (
		key   = "0123456789abcdef0123456789abcdef"
		other = "fedcba9876543210fedcba9876543210"
	)

	encrypted, err := EncryptSecret("totp-secret", key)
	if err != nil {
		t.Fatalf("EncryptSecret failed: %v", err)
	}
	tampered, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		t.Fatalf("decode encrypted secret: %v", err)
	}
	tampered[len(tampered)-1] ^= 0xff

	tests := []struct {
		name            string
		encrypted       string
		key             string
		wantErrContains string
	}{
		{
			name:            "not base64",
			encrypted:       "!!!not-base64!!!",
			key:             key,
			wantErrContains: "crypto: decode encrypted secret",
		},
		{
			name:            "empty decoded",
			encrypted:       "",
			key:             key,
			wantErrContains: "crypto: encrypted secret is too short",
		},
		{
			name:            "shorter than nonce",
			encrypted:       base64.StdEncoding.EncodeToString(make([]byte, 11)),
			key:             key,
			wantErrContains: "crypto: encrypted secret is too short",
		},
		{
			name:            "wrong key",
			encrypted:       encrypted,
			key:             other,
			wantErrContains: "crypto: decrypt secret",
		},
		{
			name:            "tampered bytes",
			encrypted:       base64.StdEncoding.EncodeToString(tampered),
			key:             key,
			wantErrContains: "crypto: decrypt secret",
		},
		{
			name:            "nonce only",
			encrypted:       base64.StdEncoding.EncodeToString(make([]byte, 12)),
			key:             key,
			wantErrContains: "crypto: decrypt secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecryptSecret(tt.encrypted, tt.key)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil (plaintext=%q)", tt.wantErrContains, got)
			}
			if !strings.Contains(err.Error(), tt.wantErrContains) {
				t.Errorf("expected error containing %q, got %q", tt.wantErrContains, err.Error())
			}
			if got != "" {
				t.Errorf("expected empty plaintext on error, got %q", got)
			}
		})
	}
}

func TestDecryptSecret_AnyKeyLength(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "one character", key: "k"},
		{name: "hundred characters", key: strings.Repeat("a", 100)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const plainText = "arbitrary-secret"

			encrypted, err := EncryptSecret(plainText, tt.key)
			if err != nil {
				t.Fatalf("EncryptSecret failed: %v", err)
			}
			got, err := DecryptSecret(encrypted, tt.key)
			if err != nil {
				t.Fatalf("DecryptSecret failed: %v", err)
			}
			if got != plainText {
				t.Errorf("expected %q, got %q", plainText, got)
			}
		})
	}
}

func TestNewCipher(t *testing.T) {
	aead, err := newCipher("test-key")
	if err != nil {
		t.Fatalf("newCipher failed: %v", err)
	}
	if got := aead.NonceSize(); got != 12 {
		t.Errorf("expected nonce size 12, got %d", got)
	}
	if got := aead.Overhead(); got != 16 {
		t.Errorf("expected overhead 16, got %d", got)
	}
}
