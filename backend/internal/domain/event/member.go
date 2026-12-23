package event

import (
	"time"
)

type RSVPStatus string

type Role string

const (
	StatusPending   RSVPStatus = "pending"
	StatusDeclined  RSVPStatus = "declined"
	StatusConfirmed RSVPStatus = "confirmed"

	RoleOwner  Role = "owner"
	RoleMember Role = "member"
	RoleViewer Role = "viewer"
)

type Member struct {
	EventID    int64
	UserID     int64
	Role       Role
	RSVPStatus RSVPStatus
	AddedAt    time.Time
	UpdatedAt  time.Time
}

func (m *Member) CanAddMembers() bool {
	return m.Role == RoleOwner
}
