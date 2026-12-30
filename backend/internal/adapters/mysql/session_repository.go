package mysql

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"niverwizard/internal/domain/session"
	"time"
)

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) FindByToken(ctx context.Context, token string) (*session.Session, error) {
	var model SessionModel
	err := r.db.WithContext(ctx).
		Where("token_hash = ?", token).
		Take(&model).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, session.ErrUnauthenticated
	}

	if err != nil {
		return nil, fmt.Errorf("find auth by token: %w", err)
	}
	return model.toDomain(), nil
}

func (r *SessionRepository) Create(ctx context.Context, sess *session.Session) (*session.Session, error) {
	if sess == nil {
		return nil, errNilSessionProvided
	}

	model := fromSessionDomain(sess)
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return model.toDomain(), nil
}

func (r *SessionRepository) UpdateExpiresAt(ctx context.Context, id int64, expiresAt time.Time) error {
	expUnix := toUnix(expiresAt)
	err := r.db.WithContext(ctx).
		Model(&SessionModel{}).
		Where("id = ? AND exp_at < ?", id, expUnix).
		Update("exp_at", expUnix).
		Error
	if err != nil {
		return fmt.Errorf("update session exp_at: %w", err)
	}
	return nil
}

func (r *SessionRepository) DeleteByID(ctx context.Context, id int64) error {
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&SessionModel{}).
		Error
	if err != nil {
		return fmt.Errorf("delete session by id: %w", err)
	}
	return nil
}

func (r *SessionRepository) DeleteByTokenHash(ctx context.Context, tokenHash string) error {
	err := r.db.WithContext(ctx).
		Where("token_hash = ?", tokenHash).
		Delete(&SessionModel{}).
		Error
	if err != nil {
		return fmt.Errorf("delete session by token: %w", err)
	}
	return nil
}

func (r *SessionRepository) DeleteAllByUserID(ctx context.Context, userID int64) error {
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&SessionModel{}).
		Error
	if err != nil {
		return fmt.Errorf("delete all sessions by user id: %w", err)
	}
	return nil
}
