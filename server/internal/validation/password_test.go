package validation

import (
	"strings"
	"testing"
)

func TestIsValidPassword(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "empty", input: "", want: false},
		{name: "nine runes", input: "Aa1!bcdef", want: false},
		{name: "ten runes", input: "Aa1!bcdefg", want: true},
		{name: "128 runes", input: "Aa1!" + strings.Repeat("b", 124), want: true},
		{name: "129 runes", input: "Aa1!" + strings.Repeat("b", 125), want: false},
		{name: "ten unicode runes", input: "Ää1!" + strings.Repeat("é", 6), want: true},
		{name: "128 unicode runes", input: "Ää1!" + strings.Repeat("é", 124), want: true},
		{name: "129 unicode runes", input: "Ää1!" + strings.Repeat("é", 125), want: false},
		{name: "missing uppercase", input: "aa1!bcdefg", want: false},
		{name: "missing lowercase", input: "AA1!BCDEFG", want: false},
		{name: "missing digit", input: "Aa!!bcdefg", want: false},
		{name: "missing special", input: "Aa11bcdefg", want: false},
		{name: "space does not count as special", input: "Aa1 bcdefg", want: false},
		{name: "tab does not count as special", input: "Aa1\tbcdefg", want: false},
		{name: "newline does not count as special", input: "Aa1\nbcdefg", want: false},
		{name: "spaces do not count as letters", input: "   1!bcdef", want: false},
		{name: "leading space allowed", input: " Aa1!bcdef", want: true},
		{name: "trailing space allowed", input: "Aa1!bcdef ", want: true},
		{name: "unicode symbol as special", input: "Aa1🔒bcdefg", want: true},
		{name: "unicode letters", input: "Ωω1!bcdefg", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidPassword(tt.input); got != tt.want {
				t.Errorf("IsValidPassword(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsValidPasswordInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "empty", input: "", want: false},
		{name: "one rune", input: "a", want: true},
		{name: "single space", input: " ", want: true},
		{name: "spaces around text", input: " simple ", want: true},
		{name: "128 runes", input: strings.Repeat("a", 128), want: true},
		{name: "129 runes", input: strings.Repeat("a", 129), want: false},
		{name: "128 unicode runes", input: strings.Repeat("é", 128), want: true},
		{name: "129 unicode runes", input: strings.Repeat("é", 129), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidPasswordInput(tt.input); got != tt.want {
				t.Errorf("IsValidPasswordInput(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func TestPasswordValidationMessage(t *testing.T) {
	const want = "Password must be 10-128 characters and include an uppercase letter, a lowercase letter, a number and a special character"
	if got := PasswordValidationMessage(); got != want {
		t.Errorf("PasswordValidationMessage() = %q, want %q", got, want)
	}
}
