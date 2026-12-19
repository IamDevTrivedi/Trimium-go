package validation

import (
	"strings"
	"testing"
)

func TestIsValidMFADeviceName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "empty", input: "", want: false},
		{name: "one rune", input: "a", want: true},
		{name: "fifty runes", input: strings.Repeat("a", 50), want: true},
		{name: "fifty-one runes", input: strings.Repeat("a", 51), want: false},
		{name: "fifty unicode runes", input: strings.Repeat("é", 50), want: true},
		{name: "fifty-one unicode runes", input: strings.Repeat("é", 51), want: false},
		{name: "internal space", input: "My Phone 1", want: true},
		{name: "unicode emoji", input: "📱", want: true},
		{name: "leading space", input: " phone", want: false},
		{name: "trailing space", input: "phone ", want: false},
		{name: "both spaces", input: " phone ", want: false},
		{name: "leading tab", input: "\tphone", want: false},
		{name: "trailing newline", input: "phone\n", want: false},
		{name: "space only", input: " ", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidMFADeviceName(tt.input); got != tt.want {
				t.Errorf("IsValidMFADeviceName(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func TestMFADeviceNameValidationMessage(t *testing.T) {
	const want = "Device name must be 1-50 characters"
	if got := MFADeviceNameValidationMessage(); got != want {
		t.Errorf("MFADeviceNameValidationMessage() = %q, want %q", got, want)
	}
}

func TestIsValidMFACode(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{name: "empty", code: "", want: false},
		{name: "five digits", code: "12345", want: false},
		{name: "six zeros", code: "000000", want: true},
		{name: "six digits", code: "123456", want: true},
		{name: "six nines", code: "999999", want: true},
		{name: "seven digits", code: "1234567", want: false},
		{name: "letter", code: "12345a", want: false},
		{name: "leading space", code: " 12345", want: false},
		{name: "trailing space", code: "12345 ", want: false},
		{name: "internal space", code: "123 45", want: false},
		{name: "six non-ASCII digits", code: "١٢٣٤٥٦", want: false},
		{name: "non-ASCII digits totaling six bytes", code: "١٢٣", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidMFACode(tt.code); got != tt.want {
				t.Errorf("IsValidMFACode(%q) = %t, want %t", tt.code, got, tt.want)
			}
		})
	}
}

func TestMFACodeValidationMessage(t *testing.T) {
	const want = "Authentication code must be 6 digits"
	if got := MFACodeValidationMessage(); got != want {
		t.Errorf("MFACodeValidationMessage() = %q, want %q", got, want)
	}
}

func TestIsValidMFARecoveryCode(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{name: "empty", code: "", want: false},
		{name: "nine bytes", code: "123456789", want: false},
		{name: "ten ASCII bytes", code: "ABCDE12345", want: true},
		{name: "ten spaces", code: "          ", want: true},
		{name: "ten symbols", code: "!@#$%^&*()", want: true},
		{name: "leading space ten bytes", code: " 123456789", want: true},
		{name: "trailing space ten bytes", code: "123456789 ", want: true},
		{name: "five unicode runes totaling ten bytes", code: "ééééé", want: true},
		{name: "ten unicode runes totaling twenty bytes", code: "éééééééééé", want: false},
		{name: "eleven bytes", code: "12345678901", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidMFARecoveryCode(tt.code); got != tt.want {
				t.Errorf("IsValidMFARecoveryCode(%q) = %t, want %t", tt.code, got, tt.want)
			}
		})
	}
}

func TestMFARecoveryCodeValidationMessage(t *testing.T) {
	const want = "Invalid recovery code"
	if got := MFARecoveryCodeValidationMessage(); got != want {
		t.Errorf("MFARecoveryCodeValidationMessage() = %q, want %q", got, want)
	}
}
