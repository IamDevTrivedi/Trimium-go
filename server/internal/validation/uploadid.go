package validation

// IsValidUploadID accepts exactly 24 lowercase hex characters, the string form of a MongoDB ObjectId.
func IsValidUploadID(id string) bool {
	return isObjectIDHex(id)
}

// UploadIDValidationMessage states the IsValidUploadID rule.
func UploadIDValidationMessage() string {
	return "Invalid upload id"
}
