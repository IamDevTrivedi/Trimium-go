package crypto

import (
	"encoding/base64"
	"testing"
)

func FuzzDecryptSecret(f *testing.F) {
	const seedKey = "0123456789abcdef0123456789abcdef"

	validCiphertext, err := EncryptSecret("totp-secret-value", seedKey)
	if err != nil {
		f.Fatalf("seed EncryptSecret failed: %v", err)
	}

	f.Add("", seedKey)
	f.Add("", "")
	f.Add(validCiphertext, seedKey)
	f.Add(validCiphertext, "different-key")
	f.Add("!!!not-base64!!!", seedKey)
	f.Add(base64.StdEncoding.EncodeToString(make([]byte, 11)), seedKey)
	f.Add(base64.StdEncoding.EncodeToString(make([]byte, 12)), seedKey)
	f.Add(base64.StdEncoding.EncodeToString(make([]byte, 28)), seedKey)

	f.Fuzz(func(t *testing.T, encrypted, key string) {
		got, err := DecryptSecret(encrypted, key)
		if err != nil && got != "" {
			t.Errorf("expected empty plaintext on error %v, got %q", err, got)
		}
	})
}

func FuzzAESRoundTrip(f *testing.F) {
	f.Add("", "")
	f.Add("", "k")
	f.Add("hello", "0123456789abcdef0123456789abcdef")
	f.Add("héllo 世界 🔐", "short-key")
	f.Add("JBSWY3DPEHPK3PXP", "another-very-long-key-value-0123456789abcdef")

	f.Fuzz(func(t *testing.T, plainText, key string) {
		encrypted, err := EncryptSecret(plainText, key)
		if err != nil {
			t.Fatalf("EncryptSecret failed: %v", err)
		}

		got, err := DecryptSecret(encrypted, key)
		if err != nil {
			t.Fatalf("DecryptSecret failed: %v", err)
		}
		if got != plainText {
			t.Errorf("round-trip mismatch: got %q, want %q", got, plainText)
		}
	})
}
