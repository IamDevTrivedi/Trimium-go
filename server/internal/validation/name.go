package validation

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MinNameLength = 1
	MaxNameLength = 50
)

// IsValidName accepts 1 to 50 characters made of letters, spaces, hyphens and apostrophes, with at least one letter and no leading or trailing space.
func IsValidName(name string) bool {
	length := utf8.RuneCountInString(name)
	if length < MinNameLength || length > MaxNameLength {
		return false
	}
	if name != strings.TrimSpace(name) {
		return false
	}

	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsMark(r), r == ' ', r == '-', r == '\'':
		default:
			return false
		}
	}

	return hasLetter
}

// FirstNameValidationMessage states the IsValidName rule for a first name.
func FirstNameValidationMessage() string {
	return fmt.Sprintf(
		"First name must be %d-%d characters and contain only letters, spaces, hyphens and apostrophes",
		MinNameLength, MaxNameLength,
	)
}

// LastNameValidationMessage states the IsValidName rule for a last name.
func LastNameValidationMessage() string {
	return fmt.Sprintf(
		"Last name must be %d-%d characters and contain only letters, spaces, hyphens and apostrophes",
		MinNameLength, MaxNameLength,
	)
}
