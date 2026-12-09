package mysql

import (
	"niverwizard/internal/domain/session"
	"time"
)

type SessionModel struct {
	ID            int    `gorm:"column:id"`
	UserID        int64  `gorm:"column:user_id"`
	TokenHash     string `gorm:"column:token_hash"`
	UserAgent     string `gorm:"column:user_agent"`
	IPAddress     string `gorm:"column:ip_address"`
	DurationMins  int    `gorm:"column:duration_mins"`
	HardExpiresAt int64  `gorm:"column:hard_exp_at"`
	LastSlideAt   int64  `gorm:"column:last_slide_at"`
	CreatedAt     int64  `gorm:"column:created_at"`
}

func (*SessionModel) TableName() string {
	return "sessions"
}

func (s *SessionModel) toDomain() *session.Session {
	return &session.Session{
		ID:              s.ID,
		UserID:          s.UserID,
		TokenHash:       s.TokenHash,
		UserAgent:       s.UserAgent,
		IPAddress:       s.IPAddress,
		SessionDuration: time.Duration(s.DurationMins) * time.Minute,
		HardExpiresAt:   *toTime(&s.HardExpiresAt),
		LastSlideAt:     *toTime(&s.LastSlideAt),
		CreatedAt:       *toTime(&s.CreatedAt),
	}
}

func fromSessionDomain(sess *session.Session) *SessionModel {
	return &SessionModel{
		ID:            sess.ID,
		UserID:        sess.UserID,
		TokenHash:     sess.TokenHash,
		UserAgent:     sess.UserAgent,
		IPAddress:     sess.IPAddress,
		DurationMins:  int(sess.SessionDuration.Minutes()),
		HardExpiresAt: toUnix(sess.HardExpiresAt),
		LastSlideAt:   toUnix(sess.LastSlideAt),
		CreatedAt:     toUnix(sess.CreatedAt),
	}
}
