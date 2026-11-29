package crypto

import (
	"errors"
	"strings"
	"testing"
)

func TestGenerateOTP(t *testing.T) {
	tests := []struct {
		name    string
		length  int
		wantErr bool
	}{
		{name: "length one", length: 1},
		{name: "length six", length: 6},
		{name: "length twelve", length: 12},
		{name: "length zero", length: 0, wantErr: true},
		{name: "length negative", length: -3, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			otp, err := GenerateOTP(tt.length)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (otp %q)", otp)
				}
				if otp != "" {
					t.Errorf("expected empty otp on error, got %q", otp)
				}
				if !strings.Contains(err.Error(), "greater than zero") {
					t.Errorf("expected length validation error, got %q", err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if len(otp) != tt.length {
				t.Errorf("expected otp length %d, got %d", tt.length, len(otp))
			}
			for i, r := range otp {
				if !strings.ContainsRune(otpCharset, r) {
					t.Errorf("otp contains invalid character %q at position %d", r, i)
				}
			}
		})
	}
}

func TestGenerateOTP_Randomness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 20; i++ {
		otp, err := GenerateOTP(6)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		seen[otp] = true
	}

	if len(seen) < 2 {
		t.Errorf("expected random otps to vary, saw %d distinct values", len(seen))
	}
}

func TestValidateOTP(t *testing.T) {
	tests := []struct {
		name          string
		otp           string
		expectedLen   int
		wantErr       error
		wantErrSubstr string
	}{
		{
			name:        "valid alphanumeric otp",
			otp:         "ABC123",
			expectedLen: 6,
			wantErr:     nil,
		},
		{
			name:          "wrong length",
			otp:           "ABC12",
			expectedLen:   6,
			wantErr:       ErrOTPLength,
			wantErrSubstr: "expected 6, got 5",
		},
		{
			name:          "empty otp",
			otp:           "",
			expectedLen:   6,
			wantErr:       ErrOTPLength,
			wantErrSubstr: "expected 6, got 0",
		},
		{
			name:          "lowercase rejected",
			otp:           "abc123",
			expectedLen:   6,
			wantErr:       ErrOTPCharset,
			wantErrSubstr: "invalid character at position 0",
		},
		{
			name:          "symbol rejected",
			otp:           "ABC12!",
			expectedLen:   6,
			wantErr:       ErrOTPCharset,
			wantErrSubstr: "invalid character at position 5",
		},
		{
			name:        "non otp length passes when it matches expectation",
			otp:         "1234",
			expectedLen: 4,
			wantErr:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateOTP(tt.otp, tt.expectedLen)

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErrSubstr != "" && !strings.Contains(err.Error(), tt.wantErrSubstr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErrSubstr, err.Error())
			}
		})
	}
}

func TestValidateOTP_InvalidExpectedLength(t *testing.T) {
	for _, length := range []int{0, -1} {
		err := ValidateOTP("ABC123", length)
		if err == nil {
			t.Errorf("expected error for expected length %d, got nil", length)
			continue
		}
		if errors.Is(err, ErrOTPLength) || errors.Is(err, ErrOTPCharset) {
			t.Errorf("expected generic length validation error, got %v", err)
		}
	}
}

func TestConstantTimeEqual(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{name: "equal", a: "ABC123", b: "ABC123", want: true},
		{name: "different same length", a: "ABC123", b: "ABC124", want: false},
		{name: "different lengths", a: "ABC123", b: "ABC12", want: false},
		{name: "both empty", a: "", b: "", want: true},
		{name: "one empty", a: "", b: "ABC123", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ConstantTimeEqual(tt.a, tt.b); got != tt.want {
				t.Errorf("ConstantTimeEqual(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
