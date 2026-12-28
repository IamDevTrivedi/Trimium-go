package validation

import (
	"fmt"
	"strings"
)

// IsOneOf accepts value when it equals one of the allowed values.
func IsOneOf(value string, allowed []string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}

	return false
}

// OneOfValidationMessage states the IsOneOf rule for a field, listing at least two allowed values in the given order.
func OneOfValidationMessage(field string, allowed []string) string {
	last := len(allowed) - 1

	return fmt.Sprintf(
		"%s must be %s or %s",
		field, strings.Join(allowed[:last], ", "), allowed[last],
	)
}
