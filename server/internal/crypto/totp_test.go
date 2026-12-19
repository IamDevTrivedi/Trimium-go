package crypto

import (
	"encoding/base32"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestNewTOTPKey(t *testing.T) {
	const (
		issuer      = "Trimium"
		accountName = "alice@example.com"
	)

	secret, rawURL, err := NewTOTPKey(issuer, accountName)
	if err != nil {
		t.Fatalf("NewTOTPKey failed: %v", err)
	}

	decoded, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatalf("secret %q is not valid base32: %v", secret, err)
	}
	if len(decoded) != 20 {
		t.Errorf("expected 20-byte decoded secret, got %d", len(decoded))
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("url.Parse(%q) failed: %v", rawURL, err)
	}
	if parsed.Scheme != "otpauth" {
		t.Errorf("expected scheme otpauth, got %q", parsed.Scheme)
	}
	if parsed.Host != "totp" {
		t.Errorf("expected host totp, got %q", parsed.Host)
	}
	if !strings.Contains(parsed.Path, issuer) || !strings.Contains(parsed.Path, accountName) {
		t.Errorf("expected path %q to contain issuer %q and account %q", parsed.Path, issuer, accountName)
	}

	query := parsed.Query()
	checks := map[string]string{
		"secret":    secret,
		"period":    "30",
		"digits":    "6",
		"algorithm": "SHA1",
	}
	for param, want := range checks {
		if got := query.Get(param); got != want {
			t.Errorf("expected query %s=%q, got %q", param, want, got)
		}
	}

	at := time.Unix(1700000000, 0).UTC()
	code, err := totp.GenerateCode(secret, at)
	if err != nil {
		t.Fatalf("totp.GenerateCode failed: %v", err)
	}
	if !VerifyTOTP(code, secret, at) {
		t.Errorf("expected generated code %q to verify against secret", code)
	}

	otherSecret, otherURL, err := NewTOTPKey(issuer, accountName)
	if err != nil {
		t.Fatalf("second NewTOTPKey failed: %v", err)
	}
	if secret == otherSecret {
		t.Error("expected two generated secrets to differ")
	}
	if rawURL == otherURL {
		t.Error("expected two generated URLs to differ")
	}
}

func TestVerifyTOTP(t *testing.T) {
	const testKey = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	at := time.Unix(1700000000, 0).UTC()

	codeAt, err := totp.GenerateCode(testKey, at)
	if err != nil {
		t.Fatalf("totp.GenerateCode at failed: %v", err)
	}
	codePrev, err := totp.GenerateCode(testKey, at.Add(-30*time.Second))
	if err != nil {
		t.Fatalf("totp.GenerateCode prev failed: %v", err)
	}
	codeNext, err := totp.GenerateCode(testKey, at.Add(30*time.Second))
	if err != nil {
		t.Fatalf("totp.GenerateCode next failed: %v", err)
	}
	codeMinus60, err := totp.GenerateCode(testKey, at.Add(-60*time.Second))
	if err != nil {
		t.Fatalf("totp.GenerateCode -60s failed: %v", err)
	}
	codePlus60, err := totp.GenerateCode(testKey, at.Add(60*time.Second))
	if err != nil {
		t.Fatalf("totp.GenerateCode +60s failed: %v", err)
	}

	lastDigit := byte('0')
	if codeAt[5] == '0' {
		lastDigit = '1'
	}
	wrongCode := codeAt[:5] + string(lastDigit)

	tests := []struct {
		name   string
		code   string
		secret string
		want   bool
	}{
		{name: "own step", code: codeAt, secret: testKey, want: true},
		{name: "previous step -30s", code: codePrev, secret: testKey, want: true},
		{name: "next step +30s", code: codeNext, secret: testKey, want: true},
		{name: "too old -60s", code: codeMinus60, secret: testKey, want: false},
		{name: "too new +60s", code: codePlus60, secret: testKey, want: false},
		{name: "wrong code", code: wrongCode, secret: testKey, want: false},
		{name: "five digits", code: codeAt[:5], secret: testKey, want: false},
		{name: "seven digits", code: codeAt + "0", secret: testKey, want: false},
		{name: "letters", code: "abcdef", secret: testKey, want: false},
		{name: "empty code", code: "", secret: testKey, want: false},
		{name: "invalid base32 secret", code: codeAt, secret: "not!base32", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := VerifyTOTP(tt.code, tt.secret, at); got != tt.want {
				t.Errorf("VerifyTOTP(%q, %q, at) = %v, want %v", tt.code, tt.secret, got, tt.want)
			}
		})
	}
}
