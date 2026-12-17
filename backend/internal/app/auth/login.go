package auth

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"niverwizard/internal/domain/session"
	"niverwizard/internal/domain/user"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountInactive    = errors.New("account is inactive")
)

type LoginCommand struct {
	Username  string
	Password  string
	UserAgent string
	ClientIP  netip.Addr
}

type LoginUseCase struct {
	users    *user.Service
	sessions *session.Service
}

func NewLoginUseCase(users *user.Service, sessions *session.Service) *LoginUseCase {
	return &LoginUseCase{users: users, sessions: sessions}
}

func (uc *LoginUseCase) Execute(ctx context.Context, cmd *LoginCommand) (*session.IssuedSession, error) {
	u, err := uc.users.VerifyPassword(ctx, cmd.Username, cmd.Password)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) || errors.Is(err, user.ErrInvalidPassword) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("verify credentials: %w", err)
	}

	if !u.IsActive() {
		return nil, ErrAccountInactive
	}

	issued, err := uc.sessions.Issue(ctx, &session.IssueParams{
		UserID:    u.ID,
		UserAgent: cmd.UserAgent,
		ClientIP:  cmd.ClientIP,
	})
	if err != nil {
		return nil, fmt.Errorf("issue session: %w", err)
	}

	return issued, nil
}
