package database

// MongoDB
const (
	UsersCollection          = "users"
	MFACollection            = "mfa"
	SessionsCollection       = "sessions"
	RefreshTokensCollection  = "refresh_tokens"
	PendingUploadsCollection = "pending_uploads"
)

// S3 & Related
const S3PublicPrefix = "public/"

const (
	fallbackProfilePhotoObjectName  = "fallback-profile-photo"
	fallbackProfilePhotoContentType = "image/webp"
	corsMaxAgeSeconds               = int32(3000)
)
