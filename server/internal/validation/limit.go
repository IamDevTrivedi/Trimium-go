package validation

import "fmt"

const (
	MinLimit     = 1
	MaxLimit     = 100
	DefaultLimit = 10
)

// IsValidLimit accepts a whole number from MinLimit to MaxLimit, written with digits only.
func IsValidLimit(raw string) bool {
	limit, ok := wholeNumber(raw)

	return ok && limit >= MinLimit && limit <= MaxLimit
}

// LimitValidationMessage states the IsValidLimit rule.
func LimitValidationMessage() string {
	return fmt.Sprintf("Limit must be a whole number from %d to %d", MinLimit, MaxLimit)
}
