package workspace

import "time"

const (
	RoleViewer = "viewer"
	RoleMember = "member"
	RoleAdmin  = "admin"
)

// Roles lists the three roles from least to most permissive
var Roles = []string{RoleViewer, RoleMember, RoleAdmin}

const (
	eventWorkspaceCreated = "workspace.created"
	eventWorkspaceUpdated = "workspace.updated"
)

// InvitationExpiry is how long a workspace invitation stays answerable after it is sent.
const InvitationExpiry = 7 * 24 * time.Hour
