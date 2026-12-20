package validation

const SessionIDLength = ObjectIDLength

// IsValidSessionID accepts exactly 24 lowercase hex characters, the string form of a MongoDB ObjectId.
func IsValidSessionID(id string) bool {
	return isObjectIDHex(id)
}

// SessionIDValidationMessage states the IsValidSessionID rule.
func SessionIDValidationMessage() string {
	return "Invalid session id"
}
