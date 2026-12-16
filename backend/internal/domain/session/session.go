package session

import (
	"net/netip"
	"time"
)

type Session struct {
	ID              int64
	UserID          int64
	TokenHash       string
	UserAgent       string
	IPAddress       netip.Addr
	SessionDuration time.Duration
	HardExpiresAt   time.Time
	LastSlideAt     time.Time
	CreatedAt       time.Time
}

func (s *Session) ExpiresAt() time.Time {
	return s.LastSlideAt.Add(s.SessionDuration)
}

func (s *Session) Expired() bool {
	now := time.Now().UTC()
	return now.After(s.ExpiresAt()) || now.After(s.HardExpiresAt)
}

// ShouldSlide reports whether enough time has passed to justify a DB write.
func (s *Session) ShouldSlide(now time.Time, threshold time.Duration) bool {
	return now.Sub(s.LastSlideAt) >= threshold
}

func (s *Session) Slide(now time.Time) {
	s.LastSlideAt = now.UTC()
}
