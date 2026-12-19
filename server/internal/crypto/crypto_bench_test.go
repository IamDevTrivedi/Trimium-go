package crypto

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func BenchmarkEncryptSecret(b *testing.B) {
	const plainText = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

	encKey, err := NewToken(32)
	if err != nil {
		b.Fatalf("NewToken failed: %v", err)
	}

	for b.Loop() {
		if _, err := EncryptSecret(plainText, encKey); err != nil {
			b.Fatalf("EncryptSecret failed: %v", err)
		}
	}
}

func BenchmarkDecryptSecret(b *testing.B) {
	const plainText = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

	encKey, err := NewToken(32)
	if err != nil {
		b.Fatalf("NewToken failed: %v", err)
	}

	encrypted, err := EncryptSecret(plainText, encKey)
	if err != nil {
		b.Fatalf("EncryptSecret failed: %v", err)
	}

	for b.Loop() {
		if _, err := DecryptSecret(encrypted, encKey); err != nil {
			b.Fatalf("DecryptSecret failed: %v", err)
		}
	}
}

func BenchmarkNewAccessToken(b *testing.B) {
	signingKey, err := NewToken(32)
	if err != nil {
		b.Fatalf("NewToken failed: %v", err)
	}

	for b.Loop() {
		if _, err := NewAccessToken("user-123", "sess-456", signingKey, 15*time.Minute); err != nil {
			b.Fatalf("NewAccessToken failed: %v", err)
		}
	}
}

func BenchmarkVerifyAccessToken(b *testing.B) {
	signingKey, err := NewToken(32)
	if err != nil {
		b.Fatalf("NewToken failed: %v", err)
	}

	token, err := NewAccessToken("user-123", "sess-456", signingKey, time.Hour)
	if err != nil {
		b.Fatalf("NewAccessToken failed: %v", err)
	}

	for b.Loop() {
		if _, err := VerifyAccessToken(token, signingKey); err != nil {
			b.Fatalf("VerifyAccessToken failed: %v", err)
		}
	}
}

func BenchmarkSHA256Hex(b *testing.B) {
	const sample = "refresh-token-value-0123456789abcdef0123456789abcdef"

	for b.Loop() {
		_ = SHA256Hex(sample)
	}
}

func BenchmarkNewToken(b *testing.B) {
	for b.Loop() {
		if _, err := NewToken(32); err != nil {
			b.Fatalf("NewToken failed: %v", err)
		}
	}
}

func BenchmarkNewRecoveryCode(b *testing.B) {
	for b.Loop() {
		if _, err := NewRecoveryCode(10); err != nil {
			b.Fatalf("NewRecoveryCode failed: %v", err)
		}
	}
}

func BenchmarkVerifyTOTP(b *testing.B) {
	totpKey, _, err := NewTOTPKey("Trimium", "ada@example.com")
	if err != nil {
		b.Fatalf("NewTOTPKey failed: %v", err)
	}

	at := time.Unix(1_700_000_000, 0).UTC()
	code, err := totp.GenerateCode(totpKey, at)
	if err != nil {
		b.Fatalf("totp.GenerateCode failed: %v", err)
	}

	for b.Loop() {
		if !VerifyTOTP(code, totpKey, at) {
			b.Fatal("VerifyTOTP returned false for valid code")
		}
	}
}
