package session

import (
	"net/netip"
	"time"
)

type Session struct {
	ID            int64
	UserID        int64
	TokenHash     string
	UserAgent     string
	IPAddress     netip.Addr
	ExpiresAt     time.Time
	HardExpiresAt time.Time
	CreatedAt     time.Time
}

func (s *Session) Expired(now time.Time) bool {
	return !now.Before(s.ExpiresAt) || !now.Before(s.HardExpiresAt)
}

// ShouldSlide reports whether extending the idle expiry is due and would
// actually move the expiry forward without exceeding the hard expiry.
func (s *Session) ShouldSlide(now time.Time, idleTTL, threshold time.Duration) bool {
	newExpiresAt := now.Add(idleTTL)
	if newExpiresAt.After(s.HardExpiresAt) {
		newExpiresAt = s.HardExpiresAt
	}
	return newExpiresAt.After(s.ExpiresAt) && !s.ExpiresAt.After(now.Add(idleTTL-threshold))
}

func (s *Session) Slide(now time.Time, idleTTL time.Duration) {
	s.ExpiresAt = now.UTC().Add(idleTTL)
	if s.ExpiresAt.After(s.HardExpiresAt) {
		s.ExpiresAt = s.HardExpiresAt
	}
}
