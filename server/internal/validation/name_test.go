package validation

import (
	"strings"
	"testing"
)

func TestIsValidName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "empty", input: "", want: false},
		{name: "one letter", input: "A", want: true},
		{name: "fifty letters", input: strings.Repeat("a", 50), want: true},
		{name: "fifty-one letters", input: strings.Repeat("a", 51), want: false},
		{name: "fifty unicode runes", input: strings.Repeat("é", 50), want: true},
		{name: "fifty-one unicode runes", input: strings.Repeat("é", 51), want: false},
		{name: "space hyphen apostrophe", input: "Anne-Marie O'Brien", want: true},
		{name: "accented letter", input: "José", want: true},
		{name: "combining mark", input: "e\u0301", want: true},
		{name: "CJK script", input: "山田太郎", want: true},
		{name: "Cyrillic script", input: "Александра", want: true},
		{name: "combining mark only", input: "\u0301", want: false},
		{name: "hyphen only", input: "-", want: false},
		{name: "apostrophe only", input: "'", want: false},
		{name: "punctuation only", input: "-'", want: false},
		{name: "space only", input: " ", want: false},
		{name: "leading space", input: " Alice", want: false},
		{name: "trailing space", input: "Alice ", want: false},
		{name: "both spaces", input: " Alice ", want: false},
		{name: "tab", input: "Alice\tBob", want: false},
		{name: "newline", input: "Alice\nBob", want: false},
		{name: "digit", input: "Alice2", want: false},
		{name: "emoji", input: "Alice 😀", want: false},
		{name: "underscore", input: "Alice_Bob", want: false},
		{name: "period", input: "Alice.", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidName(tt.input); got != tt.want {
				t.Errorf("IsValidName(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func TestFirstNameValidationMessage(t *testing.T) {
	const want = "First name must be 1-50 characters and contain only letters, spaces, hyphens and apostrophes"
	if got := FirstNameValidationMessage(); got != want {
		t.Errorf("FirstNameValidationMessage() = %q, want %q", got, want)
	}
}

func TestLastNameValidationMessage(t *testing.T) {
	const want = "Last name must be 1-50 characters and contain only letters, spaces, hyphens and apostrophes"
	if got := LastNameValidationMessage(); got != want {
		t.Errorf("LastNameValidationMessage() = %q, want %q", got, want)
	}
}
