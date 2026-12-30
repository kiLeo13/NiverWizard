package user

import (
	"context"
	"fmt"
	"niverwizard/internal/idgen"
	"time"
)

type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, hash, password string) (bool, error)
}

type SearchParams struct {
	Query   string
	Limit   int
	AfterID int64
}

type SearchResult struct {
	Users   []*User
	HasMore bool
}

type Service struct {
	repo      Repository
	passwords PasswordHasher
	ids       idgen.Generator
}

func NewService(repo Repository, passwords PasswordHasher, ids idgen.Generator) *Service {
	return &Service{repo: repo, passwords: passwords, ids: ids}
}

func (s *Service) Create(ctx context.Context, params *CreateParams) (*User, error) {
	exists, err := s.repo.ExistsByUsername(ctx, params.Username)
	if err != nil {
		return nil, fmt.Errorf("check same-username exists: %w", err)
	}
	if exists {
		return nil, ErrUsernameTaken
	}

	pwdHash, err := s.passwords.Hash(ctx, params.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	id := s.ids.NewID()
	user := &User{
		ID:              int64(id),
		Bio:             "",
		Username:        params.Username,
		DisplayName:     params.DisplayName,
		PasswordHash:    pwdHash,
		ApprovalMessage: nil,
		ApprovedAt:      nil,
		ApprovedByID:    nil,
		IsAdmin:         false,
		DeletedAt:       nil,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	created, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}

func (s *Service) VerifyPassword(ctx context.Context, username, rawPwd string) (*User, error) {
	user, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("find user by username: %w", err)
	}

	ok, err := s.passwords.Verify(ctx, user.PasswordHash, rawPwd)
	if err != nil {
		return nil, fmt.Errorf("verify password hash: %w", err)
	}
	if !ok {
		return nil, ErrInvalidPassword
	}
	return user, nil
}

func (s *Service) FindByID(ctx context.Context, id int64) (*User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find user by id %d: %w", id, err)
	}
	return user, nil
}

func (s *Service) FindByUsername(ctx context.Context, username string) (*User, error) {
	user, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("find user by username: %w", err)
	}
	return user, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, params *UpdateParams) (*User, error) {
	if params == nil || params.IsEmpty() {
		return nil, ErrEmptyUpdate
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil { // this error better not be a not found...
		return nil, fmt.Errorf("find user by id %d: %w", userID, err)
	}

	if params.Bio.IsSet() {
		user.Bio = params.Bio.ValueOr("")
	}
	if displayName, ok := params.DisplayName.Get(); ok {
		user.DisplayName = displayName
	}
	if username, ok := params.Username.Get(); ok && username != user.Username {
		exists, err := s.repo.ExistsByUsername(ctx, username)
		if err != nil {
			return nil, fmt.Errorf("check same-username exists: %w", err)
		}
		if exists {
			return nil, ErrUsernameTaken
		}
		user.Username = username
	}

	user.UpdatedAt = time.Now().UTC()
	updated, err := s.repo.Update(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	return updated, nil
}

func (s *Service) Search(ctx context.Context, params *SearchParams) (*SearchResult, error) {
	users, err := s.repo.Search(ctx, params.Query, params.Limit+1, params.AfterID)
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}

	hasMore := len(users) > params.Limit
	if hasMore {
		users = users[:params.Limit]
	}
	return &SearchResult{
		Users:   users,
		HasMore: hasMore,
	}, nil
}
