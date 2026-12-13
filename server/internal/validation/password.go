package validation

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

const (
	MinPasswordLength = 10
	MaxPasswordLength = 128
)

// IsValidPassword is the rule for a new password: 10 to 128 characters with an uppercase letter, a lowercase letter, a number and a special character. Spaces count as none of them.
func IsValidPassword(password string) bool {
	length := utf8.RuneCountInString(password)
	if length < MinPasswordLength || length > MaxPasswordLength {
		return false
	}

	var hasLower, hasUpper, hasDigit, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsSpace(r):
		default:
			hasSpecial = true
		}
	}

	return hasLower && hasUpper && hasDigit && hasSpecial
}

// IsValidPasswordInput reports whether a password that is about to be checked against the stored one has a processable size: 1 to 128 characters. It is not the rule for a new password.
func IsValidPasswordInput(password string) bool {
	length := utf8.RuneCountInString(password)
	return length >= 1 && length <= MaxPasswordLength
}

// PasswordValidationMessage states the IsValidPassword rule.
func PasswordValidationMessage() string {
	return fmt.Sprintf(
		"Password must be %d-%d characters and include an uppercase letter, a lowercase letter, a number and a special character",
		MinPasswordLength, MaxPasswordLength,
	)
}
