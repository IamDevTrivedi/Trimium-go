package validation

const ObjectIDLength = 24

// isObjectIDHex reports whether id is exactly 24 lowercase hex characters, the string form of a MongoDB ObjectId.
func isObjectIDHex(id string) bool {
	if len(id) != ObjectIDLength {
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
