package emailtemplates

import (
	"strings"
	"testing"
	"time"
)

func TestResetPasswordOTPEmail_Subject(t *testing.T) {
	subject, _, err := ResetPasswordOTPEmail(ResetPasswordOTPData{
		Email: "user@example.com",
		OTP:   "ABC123",
		TTL:   15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if subject != "Your Trimium password reset code" {
		t.Errorf("expected subject %q, got %q", "Your Trimium password reset code", subject)
	}
}

func TestResetPasswordOTPEmail_Body(t *testing.T) {
	data := ResetPasswordOTPData{
		Email:    "jane.doe@example.com",
		OTP:      "XYZ789",
		TTL:      15 * time.Minute,
		Location: "London, United Kingdom",
		UA:       "Mozilla/5.0",
	}

	_, body, err := ResetPasswordOTPEmail(data)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !strings.Contains(body, "<!DOCTYPE html>") {
		t.Error("expected body to be a complete HTML document")
	}
	for _, want := range []string{
		"jane.doe@example.com",
		"XYZ789",
		"15 minutes",
		"Reset your password",
		"London, United Kingdom",
		"Mozilla/5.0",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected body to contain %q", want)
		}
	}
}

func TestResetPasswordOTPEmail_EscapesHTML(t *testing.T) {
	_, body, err := ResetPasswordOTPEmail(ResetPasswordOTPData{
		Email: `evil<img src=x onerror=alert(1)>@example.com`,
		OTP:   "ABC123",
		TTL:   15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if strings.Contains(body, "<img src=x") {
		t.Error("expected raw img tag to be escaped in body")
	}
	if !strings.Contains(body, "&lt;img") {
		t.Error("expected escaped img tag in body")
	}
}

func TestResetPasswordOTPEmail_SecurityDetailsBlock(t *testing.T) {
	withDetails := ResetPasswordOTPData{
		Email: "user@example.com",
		OTP:   "ABC123",
		TTL:   15 * time.Minute,
		IP:    "81.2.69.142",
	}

	_, body, err := ResetPasswordOTPEmail(withDetails)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	for _, want := range []string{"Security Details", "IP Address:", "81.2.69.142"} {
		if !strings.Contains(body, want) {
			t.Errorf("expected body with security details to contain %q", want)
		}
	}

	_, body, err = ResetPasswordOTPEmail(ResetPasswordOTPData{
		Email: "user@example.com",
		OTP:   "ABC123",
		TTL:   15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if strings.Contains(body, "Security Details") {
		t.Error("expected no security details block when IP, location and UA are empty")
	}
}

func TestResetPasswordOTPData_ExpiresInMinutes(t *testing.T) {
	tests := []struct {
		name string
		ttl  time.Duration
		want int
	}{
		{name: "fifteen minutes", ttl: 15 * time.Minute, want: 15},
		{name: "ninety seconds truncates", ttl: 90 * time.Second, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := ResetPasswordOTPData{TTL: tt.ttl}
			if got := data.ExpiresInMinutes(); got != tt.want {
				t.Errorf("ExpiresInMinutes() = %d, want %d", got, tt.want)
			}
		})
	}
}
