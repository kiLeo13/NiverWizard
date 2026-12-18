package mysql

import (
	"niverwizard/internal/domain/user"
	"time"
)

type UserModel struct {
	ID              int64   `gorm:"column:id;primary_key"`
	Bio             string  `gorm:"column:bio"`
	Username        string  `gorm:"column:username"`
	DisplayName     string  `gorm:"column:display_name"`
	PasswordHash    string  `gorm:"column:password_hash"`
	ApprovalMessage *string `gorm:"column:approval_message"`
	ApprovedAt      *int64  `gorm:"column:approved_at"`
	ApprovedByID    *int64  `gorm:"column:approved_by_id"`
	IsAdmin         bool    `gorm:"column:is_admin"`
	DeletedAt       *int64  `gorm:"column:deleted_at"`
	CreatedAt       int64   `gorm:"column:created_at"`
	UpdatedAt       int64   `gorm:"column:updated_at"`
}

func (*UserModel) TableName() string {
	return "users"
}

func (u *UserModel) toDomain() *user.User {
	return &user.User{
		ID:              u.ID,
		Bio:             u.Bio,
		Username:        u.Username,
		DisplayName:     u.DisplayName,
		PasswordHash:    u.PasswordHash,
		ApprovalMessage: u.ApprovalMessage,
		ApprovedAt:      toTime(u.ApprovedAt),
		ApprovedByID:    u.ApprovedByID,
		IsAdmin:         u.IsAdmin,
		DeletedAt:       toTime(u.DeletedAt),
		CreatedAt:       *toTime(&u.CreatedAt),
		UpdatedAt:       *toTime(&u.UpdatedAt),
	}
}

func fromUserDomain(user *user.User) *UserModel {
	return &UserModel{
		ID:              user.ID,
		Bio:             user.Bio,
		Username:        user.Username,
		DisplayName:     user.DisplayName,
		PasswordHash:    user.PasswordHash,
		ApprovalMessage: user.ApprovalMessage,
		ApprovedAt:      fromTime(user.ApprovedAt),
		ApprovedByID:    user.ApprovedByID,
		IsAdmin:         user.IsAdmin,
		DeletedAt:       fromTime(user.DeletedAt),
		CreatedAt:       toUnix(user.CreatedAt),
		UpdatedAt:       toUnix(user.UpdatedAt),
	}
}

func toTime(t *int64) *time.Time {
	if t == nil {
		return nil
	}
	d := time.Unix(*t, 0).UTC()
	return &d
}

func fromTime(t *time.Time) *int64 {
	if t == nil {
		return nil
	}

	d := t.UTC().Unix()
	return &d
}

func toUnix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}

	return t.UTC().Unix()
}
