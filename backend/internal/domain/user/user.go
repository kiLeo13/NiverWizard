package user

import "time"

type User struct {
	ID           int64
	Bio          string
	Username     string
	DisplayName  string
	PasswordHash string
	CreatedById  *int64
	IsAdmin      bool
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type CreateParams struct {
	Username    string
	DisplayName string
	Password    string
}

type UpdateParams struct {
	Bio         *string
	Username    *string
	DisplayName *string
}

func (u *UpdateParams) IsEmpty() bool {
	return u.Bio == nil && u.Username == nil && u.DisplayName == nil
}
