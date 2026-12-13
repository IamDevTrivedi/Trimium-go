package validation

import (
	"fmt"
	"unicode/utf8"
)

const (
	MinUsernameLength = 3
	MaxUsernameLength = 30
)

// IsValidUsername accepts 3 to 30 characters made of ASCII letters, digits and underscores. Upper and lower case are different characters.
func IsValidUsername(username string) bool {
	length := utf8.RuneCountInString(username)
	if length < MinUsernameLength || length > MaxUsernameLength {
		return false
	}

	for _, r := range username {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		default:
			return false
		}
	}

	return true
}

// UsernameValidationMessage states the IsValidUsername rule.
func UsernameValidationMessage() string {
	return fmt.Sprintf(
		"Username must be %d-%d characters and contain only letters, numbers and underscores",
		MinUsernameLength, MaxUsernameLength,
	)
}
