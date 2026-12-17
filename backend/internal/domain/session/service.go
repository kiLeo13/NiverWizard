package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/netip"
	"niverwizard/internal/idgen"
	"time"
)

type TokenHasher interface {
	Hash(token string) string
}

type IssueParams struct {
	UserID    int64
	UserAgent string
	ClientIP  netip.Addr
}

type IssuedSession struct {
	Session *Session
	Token   string
}

type Service struct {
	repo           Repository
	idleTTL        time.Duration
	hardTTL        time.Duration
	slideThreshold time.Duration
	hasher         TokenHasher
	ids            idgen.Generator
}

func NewService(
	repo Repository,
	idleTTL, hardTTL, slideThreshold time.Duration,
	hasher TokenHasher,
	ids idgen.Generator,
) *Service {
	return &Service{
		repo:           repo,
		idleTTL:        idleTTL,
		hardTTL:        hardTTL,
		slideThreshold: slideThreshold,
		hasher:         hasher,
		ids:            ids,
	}
}

func (s *Service) Resolve(ctx context.Context, token string) (*Session, error) {
	hashed := s.hasher.Hash(token)
	sess, err := s.repo.FindByToken(ctx, hashed)
	if err != nil {
		return nil, fmt.Errorf("resolve auth: %w", err)
	}

	now := time.Now().UTC()
	// Some expired sessions may remain in the db if the cleanup job hasn't run yet.
	if sess.Expired(now) {
		return nil, ErrUnauthenticated
	}

	if sess.ShouldSlide(now, s.idleTTL, s.slideThreshold) {
		sess.Slide(now, s.idleTTL)
		if err = s.repo.UpdateExpiresAt(ctx, sess.ID, sess.ExpiresAt); err != nil {
			return nil, fmt.Errorf("slide session: %w", err)
		}
	}
	return sess, nil
}

func (s *Service) Issue(ctx context.Context, params *IssueParams) (*IssuedSession, error) {
	raw, err := generateToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate session raw: %w", err)
	}

	id := s.ids.NewID()
	now := time.Now().UTC()
	hashed := s.hasher.Hash(raw)
	sess := &Session{
		ID:            int64(id),
		UserID:        params.UserID,
		TokenHash:     hashed,
		UserAgent:     params.UserAgent,
		IPAddress:     params.ClientIP,
		ExpiresAt:     minTime(now.Add(s.idleTTL), now.Add(s.hardTTL)),
		HardExpiresAt: now.Add(s.hardTTL),
		CreatedAt:     now,
	}

	created, err := s.repo.Create(ctx, sess)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return &IssuedSession{
		Session: created,
		Token:   raw,
	}, nil
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func (s *Service) Revoke(ctx context.Context, token string) error {
	tokenHash := s.hasher.Hash(token)
	err := s.repo.DeleteByTokenHash(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Service) RevokeByID(ctx context.Context, id int64) error {
	if err := s.repo.DeleteByID(ctx, id); err != nil {
		return fmt.Errorf("delete session by id: %w", err)
	}
	return nil
}

func (s *Service) RevokeAllForUser(ctx context.Context, userID int64) error {
	if err := s.repo.DeleteAllByUserID(ctx, userID); err != nil {
		return fmt.Errorf("delete all user sessions: %w", err)
	}
	return nil
}

func generateToken(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
