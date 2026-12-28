package validation

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MinWorkspaceNameLength = 1
	MaxWorkspaceNameLength = 50
)

const (
	MinWorkspaceDescriptionLength = 1
	MaxWorkspaceDescriptionLength = 500
)

// IsValidWorkspaceName accepts 1 to 50 characters with no leading or trailing space and no control characters. Any letter, mark, symbol or emoji of any script is allowed.
func IsValidWorkspaceName(name string) bool {
	return isValidWorkspaceText(name, MinWorkspaceNameLength, MaxWorkspaceNameLength)
}

// WorkspaceNameValidationMessage states the IsValidWorkspaceName rule.
func WorkspaceNameValidationMessage() string {
	return fmt.Sprintf(
		"Workspace name must be %d-%d characters",
		MinWorkspaceNameLength, MaxWorkspaceNameLength,
	)
}

// IsValidWorkspaceDescription accepts 1 to 500 characters with no leading or trailing space and no control characters. Any letter, mark, symbol or emoji of any script is allowed.
func IsValidWorkspaceDescription(description string) bool {
	return isValidWorkspaceText(
		description,
		MinWorkspaceDescriptionLength,
		MaxWorkspaceDescriptionLength,
	)
}

// WorkspaceDescriptionValidationMessage states the IsValidWorkspaceDescription rule.
func WorkspaceDescriptionValidationMessage() string {
	return fmt.Sprintf(
		"Workspace description must be %d-%d characters",
		MinWorkspaceDescriptionLength, MaxWorkspaceDescriptionLength,
	)
}

// isValidWorkspaceText accepts minLength to maxLength characters with no leading or trailing space and no control characters.
func isValidWorkspaceText(text string, minLength, maxLength int) bool {
	length := utf8.RuneCountInString(text)
	if length < minLength || length > maxLength {
		return false
	}

	if text != strings.TrimSpace(text) {
		return false
	}

	for _, r := range text {
		if unicode.IsControl(r) {
			return false
		}
	}

	return true
}
