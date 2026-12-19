package validation

import (
	"strings"
	"testing"
)

func TestIsValidUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		want     bool
	}{
		{name: "empty", username: "", want: false},
		{name: "two chars", username: "ab", want: false},
		{name: "three chars", username: "abc", want: true},
		{name: "thirty chars", username: strings.Repeat("a", 30), want: true},
		{name: "thirty-one chars", username: strings.Repeat("a", 31), want: false},
		{name: "mixed letters digits underscore", username: "User_123", want: true},
		{name: "underscores only", username: "___", want: true},
		{name: "digits only", username: "123", want: true},
		{name: "hyphen", username: "user-name", want: false},
		{name: "dot", username: "user.name", want: false},
		{name: "internal space", username: "user name", want: false},
		{name: "leading space", username: " user", want: false},
		{name: "trailing space", username: "user ", want: false},
		{name: "non-ASCII letter", username: "üser", want: false},
		{name: "two unicode runes totaling four bytes", username: "éé", want: false},
		{name: "three unicode runes", username: "ééé", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidUsername(tt.username); got != tt.want {
				t.Errorf("IsValidUsername(%q) = %t, want %t", tt.username, got, tt.want)
			}
		})
	}
}

func TestUsernameValidationMessage(t *testing.T) {
	const want = "Username must be 3-30 characters and contain only letters, numbers and underscores"
	if got := UsernameValidationMessage(); got != want {
		t.Errorf("UsernameValidationMessage() = %q, want %q", got, want)
	}
}
