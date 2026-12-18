package event

import (
	"niverwizard/internal/domain/user"
	"time"
)

type RSVPStatus string

type Role string

const (
	StatusPending   RSVPStatus = "pending"
	StatusDeclined  RSVPStatus = "declined"
	StatusConfirmed RSVPStatus = "confirmed"

	RoleOwner     Role = "owner"
	RoleOrganizer Role = "organizer"
	RoleMember    Role = "member"
	RoleViewer    Role = "viewer"
)

type Member struct {
	Role       Role
	RSVPStatus RSVPStatus
	AddedAt    time.Time
	User       *user.User
}

func (m *Member) CanUpload() bool {
	return m.Role == RoleOwner || m.Role == RoleOrganizer
}

func (m *Member) CanAddMembers() bool {
	return m.Role == RoleOwner
}
