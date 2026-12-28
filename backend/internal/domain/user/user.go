package user

import (
	"niverwizard/internal/optional"
	"time"
)

type User struct {
	ID              int64
	Bio             string
	Username        string
	DisplayName     string
	PasswordHash    string
	ApprovalMessage *string
	ApprovedAt      *time.Time
	ApprovedByID    *int64
	IsAdmin         bool
	DeletedAt       *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (u *User) IsActive() bool {
	return u.ApprovedAt != nil && u.DeletedAt == nil
}

type CreateParams struct {
	Username    string
	DisplayName string
	Password    string
}

type UpdateParams struct {
	Bio         optional.Value[string]
	Username    optional.Value[string]
	DisplayName optional.Value[string]
}

func (u *UpdateParams) IsEmpty() bool {
	if u == nil {
		return true
	}
	return !u.Bio.IsSet() && !u.Username.IsSet() && !u.DisplayName.IsSet()
}
