package validation

import "strconv"

// wholeNumber parses raw as digits only. ok is false when raw holds another character or the number does not fit an int.
func wholeNumber(raw string) (int, bool) {
	if raw == "" {
		return 0, false
	}

	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
	}

	value, err := strconv.ParseInt(raw, 10, 0)
	if err != nil {
		return 0, false
	}

	return int(value), true
}
