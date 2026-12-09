package httpauth

import (
	"niverwizard/internal/domain/session"
	"time"
)

type Session struct {
	ID            int    `json:"id"`
	UserID        int64  `json:"user_id"`
	Token         string `json:"token"`
	DurationMins  int    `json:"duration_mins"`
	HardExpiresAt string `json:"hard_exp_at"`
	LastSlideAt   string `json:"last_slide_at"`
	CreatedAt     string `json:"created_at"`
}

func fromDomain(issued *session.IssuedSession) *Session {
	s := issued.Session
	return &Session{
		ID:            s.ID,
		UserID:        s.UserID,
		Token:         issued.Token,
		DurationMins:  int(s.SessionDuration.Minutes()),
		HardExpiresAt: toIsoTimestamp(s.HardExpiresAt),
		LastSlideAt:   toIsoTimestamp(s.LastSlideAt),
		CreatedAt:     toIsoTimestamp(s.CreatedAt),
	}
}

func toIsoTimestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
