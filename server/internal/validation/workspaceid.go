package validation

// IsValidWorkspaceID accepts exactly 24 lowercase hex characters, the string form of a MongoDB ObjectId.
func IsValidWorkspaceID(id string) bool {
	return isObjectIDHex(id)
}

// WorkspaceIDValidationMessage states the IsValidWorkspaceID rule.
func WorkspaceIDValidationMessage() string {
	return "Invalid workspace id"
}
