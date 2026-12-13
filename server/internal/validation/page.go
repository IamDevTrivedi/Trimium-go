package validation

import "fmt"

const (
	MinPage     = 1
	DefaultPage = 1
)

// IsValidPage accepts a whole number of MinPage or more, written with digits only.
func IsValidPage(raw string) bool {
	page, ok := wholeNumber(raw)

	return ok && page >= MinPage
}

// PageValidationMessage states the IsValidPage rule.
func PageValidationMessage() string {
	return fmt.Sprintf("Page must be a whole number of %d or more", MinPage)
}
