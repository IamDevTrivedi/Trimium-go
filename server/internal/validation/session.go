package validation

const SessionIDLength = 24

// IsValidSessionID accepts exactly 24 lowercase hex characters, the string form of a MongoDB ObjectId.
func IsValidSessionID(id string) bool {
	if len(id) != SessionIDLength {
		return false
	}

	for i := 0; i < len(id); i++ {
		switch {
		case id[i] >= '0' && id[i] <= '9', id[i] >= 'a' && id[i] <= 'f':
		default:
			return false
		}
	}

	return true
}

// SessionIDValidationMessage states the IsValidSessionID rule.
func SessionIDValidationMessage() string {
	return "Invalid session id"
}
