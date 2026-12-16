package session

import (
	"context"
	"time"
)

type Repository interface {
	FindByToken(ctx context.Context, token string) (*Session, error)
	Create(ctx context.Context, sess *Session) (*Session, error)
	UpdateLastSlideAt(ctx context.Context, id int64, lastSlideAt time.Time) error
	DeleteByID(ctx context.Context, id int64) error
	DeleteByTokenHash(ctx context.Context, tokenHash string) error
	DeleteAllByUserID(ctx context.Context, userID int64) error
}
