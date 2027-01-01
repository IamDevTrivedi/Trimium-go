package database

// MongoDB
const (
	UsersCollection                = "users"
	MFACollection                  = "mfa"
	SessionsCollection             = "sessions"
	RefreshTokensCollection        = "refresh_tokens"
	UploadsCollection              = "uploads"
	WorkspacesCollection           = "workspaces"
	WorkspaceMembersCollection     = "workspaceMembers"
	WorkspaceInvitationsCollection = "workspaceInvitations"
	WorkspaceEventsCollection      = "workspaceEvents"
)

// S3 prefixes
const (
	publicKeyPrefix             = "public/"
	uploadKeyPrefix             = "upload/"
	profilePhoto                = "profile_photo/"
	publicProfilePhotoKeyPrefix = publicKeyPrefix + profilePhoto
	profilePhotoUploadKeyPrefix = uploadKeyPrefix + profilePhoto
)

// Profile Photo Related
const (
	FallbackProfilePhotoObjectName  = "fallback-profile-photo"
	fallbackProfilePhotoContentType = "image/webp"
	corsMaxAgeSeconds               = int32(3000)
)

// Upload lifecycle
const (
	uploadLifecycleExpirationDays = int32(1)
)
