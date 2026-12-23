package mysql

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"niverwizard/internal/domain/user"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) (*user.User, error) {
	if u == nil {
		return nil, errNilUserProvided
	}

	model := fromUserDomain(u)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return model.toDomain(), nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*user.User, error) {
	return r.findOneUser(ctx, "id = ?", id)
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*user.User, error) {
	return r.findOneUser(ctx, "username = ?", username)
}

func (r *UserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var exists int
	err := r.db.WithContext(ctx).
		Model(&UserModel{}).
		Select("1").
		Where("deleted_at IS NULL").
		Where("username = ?", username).
		Limit(1).
		Scan(&exists).
		Error
	if err != nil {
		return false, fmt.Errorf("check user existence by username: %w", err)
	}
	return exists == 1, nil
}

func (r *UserRepository) Update(ctx context.Context, u *user.User) (*user.User, error) {
	if u == nil {
		return nil, errNilUserProvided
	}

	model := fromUserDomain(u)

	result := r.db.WithContext(ctx).
		Model(&UserModel{}).
		Where("id = ?", u.ID).
		Where("deleted_at IS NULL").
		Select("*").
		Omit("id", "created_at").
		Updates(model)

	if result.Error != nil {
		return nil, fmt.Errorf("update user: %w", result.Error)
	}

	// Reload the record, so we return the actual persisted values.
	// This also handles the case where RowsAffected is zero because
	// the record already contained the same values.
	return r.FindByID(ctx, u.ID)
}

func (r *UserRepository) findOneUser(ctx context.Context, query string, args ...any) (*user.User, error) {
	var model UserModel
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Where(query, args...).
		Take(&model).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, user.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	return model.toDomain(), nil
}

func (r *UserRepository) Search(ctx context.Context, query string, limit int, afterID int64) ([]*user.User, error) {
	pattern := "%" + query + "%"
	var models []*UserModel
	err := r.db.WithContext(ctx).
		Model(&UserModel{}).
		Where("deleted_at IS NULL").
		Where("id > ?", afterID).
		Where("username LIKE ? OR display_name LIKE ?", pattern, pattern).
		Order("id ASC").
		Limit(limit).
		Find(&models).
		Error
	if err != nil {
		return nil, fmt.Errorf("find users: %w", err)
	}

	users := make([]*user.User, len(models))
	for i := range models {
		users[i] = models[i].toDomain()
	}
	return users, nil
}
