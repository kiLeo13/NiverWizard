package mysql

import (
	"niverwizard/internal/domain/user"
	"time"
)

type UserModel struct {
	ID           int64  `gorm:"column:id"`
	Bio          string `gorm:"column:bio"`
	Username     string `gorm:"column:username"`
	DisplayName  string `gorm:"column:display_name"`
	PasswordHash string `gorm:"column:password_hash"`
	CreatedById  *int64 `gorm:"column:created_by_id"`
	IsAdmin      bool   `gorm:"column:is_admin"`
	IsActive     bool   `gorm:"column:is_active"`
	CreatedAt    int64  `gorm:"column:created_at"`
	UpdatedAt    int64  `gorm:"column:updated_at"`
}

func (*UserModel) TableName() string {
	return "users"
}

func (u *UserModel) toDomain() *user.User {
	return &user.User{
		ID:           u.ID,
		Bio:          u.Bio,
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		PasswordHash: u.PasswordHash,
		CreatedById:  u.CreatedById,
		IsAdmin:      u.IsAdmin,
		IsActive:     u.IsActive,
		CreatedAt:    *toTime(&u.CreatedAt),
		UpdatedAt:    *toTime(&u.UpdatedAt),
	}
}

func fromUserDomain(user *user.User) *UserModel {
	return &UserModel{
		ID:           user.ID,
		Bio:          user.Bio,
		Username:     user.Username,
		DisplayName:  user.DisplayName,
		PasswordHash: user.PasswordHash,
		CreatedById:  user.CreatedById,
		IsAdmin:      user.IsAdmin,
		IsActive:     user.IsActive,
		CreatedAt:    toUnix(user.CreatedAt),
		UpdatedAt:    toUnix(user.UpdatedAt),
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
