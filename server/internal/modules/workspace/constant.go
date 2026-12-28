package workspace

import "time"

const (
	RoleViewer = "viewer"
	RoleMember = "member"
	RoleAdmin  = "admin"
)

// Roles lists the three roles from least to most permissive
var Roles = []string{RoleViewer, RoleMember, RoleAdmin}

// InvitationExpiry is how long a workspace invitation stays answerable after it is sent.
const InvitationExpiry = 7 * 24 * time.Hour
