package emailtemplates

import (
	"strings"
	"testing"
	"time"
)

func TestSignUpOTPEmail_Subject(t *testing.T) {
	subject, _, err := SignUpOTPEmail(SignUpOTPData{
		Email: "user@example.com",
		OTP:   "ABC123",
		TTL:   15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if subject != "Your Trimium verification code" {
		t.Errorf("expected subject %q, got %q", "Your Trimium verification code", subject)
	}
}

func TestSignUpOTPEmail_Body(t *testing.T) {
	data := SignUpOTPData{
		Email: "jane.doe@example.com",
		OTP:   "XYZ789",
		TTL:   15 * time.Minute,
		IP:    "81.2.69.142",
	}

	subject, body, err := SignUpOTPEmail(data)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if subject == "" {
		t.Error("expected non-empty subject")
	}
	if !strings.Contains(body, "<!DOCTYPE html>") {
		t.Error("expected body to be a complete HTML document")
	}
	for _, want := range []string{
		"jane.doe@example.com",
		"XYZ789",
		"15 minutes",
		"81.2.69.142",
		"Verify your email address",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected body to contain %q", want)
		}
	}
}

func TestSignUpOTPEmail_EscapesHTML(t *testing.T) {
	_, body, err := SignUpOTPEmail(SignUpOTPData{
		Email: `evil<script>alert(1)</script>@example.com`,
		OTP:   "ABC123",
		TTL:   15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if strings.Contains(body, "<script>") {
		t.Error("expected raw script tag to be escaped in body")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Error("expected escaped script tag in body")
	}
}

func TestSignUpOTPEmail_RequestDetailsBlock(t *testing.T) {
	withDetails := SignUpOTPData{
		Email:    "user@example.com",
		OTP:      "ABC123",
		TTL:      15 * time.Minute,
		IP:       "81.2.69.142",
		Location: "London, United Kingdom",
		UA:       "Mozilla/5.0",
	}

	_, body, err := SignUpOTPEmail(withDetails)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	for _, want := range []string{"Request Details", "IP Address:", "Location:", "Device:"} {
		if !strings.Contains(body, want) {
			t.Errorf("expected body with request details to contain %q", want)
		}
	}

	_, body, err = SignUpOTPEmail(SignUpOTPData{
		Email: "user@example.com",
		OTP:   "ABC123",
		TTL:   15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if strings.Contains(body, "Request Details") {
		t.Error("expected no request details block when IP, location and UA are empty")
	}
}

func TestSignUpOTPData_ExpiresInMinutes(t *testing.T) {
	tests := []struct {
		name string
		ttl  time.Duration
		want int
	}{
		{name: "fifteen minutes", ttl: 15 * time.Minute, want: 15},
		{name: "one minute", ttl: time.Minute, want: 1},
		{name: "ninety seconds truncates", ttl: 90 * time.Second, want: 1},
		{name: "zero", ttl: 0, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := SignUpOTPData{TTL: tt.ttl}
			if got := data.ExpiresInMinutes(); got != tt.want {
				t.Errorf("ExpiresInMinutes() = %d, want %d", got, tt.want)
			}
		})
	}
}
