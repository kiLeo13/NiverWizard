package mysql

import (
	"context"
	"errors"
	"fmt"
	"niverwizard/internal/domain/attachment"

	"gorm.io/gorm"
)

type AttachmentRepository struct {
	db *gorm.DB
}

func NewAttachmentRepository(db *gorm.DB) *AttachmentRepository {
	return &AttachmentRepository{db: db}
}

func (r *AttachmentRepository) Create(ctx context.Context, a *attachment.Attachment) (*attachment.Attachment, error) {
	if a == nil {
		return nil, errNilAttachmentProvided
	}

	model := fromAttachmentDomain(a)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, fmt.Errorf("persist attachment: %w", err)
	}
	return model.toDomain(), nil
}

func (r *AttachmentRepository) FindByID(ctx context.Context, id int64) (*attachment.Attachment, error) {
	var model AttachmentModel
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, attachment.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find attachment: %w", err)
	}
	return model.toDomain(), nil
}

func (r *AttachmentRepository) ListPendingExif(ctx context.Context, limit int) ([]*attachment.Attachment, error) {
	var models []*AttachmentModel
	err := r.db.WithContext(ctx).
		Model(&AttachmentModel{}).
		Where("exif_status = ?", string(attachment.StatusPending)).
		Order("id ASC").
		Limit(limit).
		Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("list pending exif attachments: %w", err)
	}

	items := make([]*attachment.Attachment, len(models))
	for i := range models {
		items[i] = models[i].toDomain()
	}
	return items, nil
}

func (r *AttachmentRepository) ListByEvent(ctx context.Context, eventID int64, limit int, afterID int64) ([]*attachment.Attachment, error) {
	var models []*AttachmentModel
	err := r.db.WithContext(ctx).
		Model(&AttachmentModel{}).
		Joins("INNER JOIN event_attachments ea ON ea.attachment_id = attachments.id").
		Where("ea.event_id = ? AND attachments.id > ?", eventID, afterID).
		Order("attachments.id ASC").
		Limit(limit).
		Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("list attachments for event %d: %w", eventID, err)
	}

	items := make([]*attachment.Attachment, len(models))
	for i := range models {
		items[i] = models[i].toDomain()
	}
	return items, nil
}

func (r *AttachmentRepository) Update(ctx context.Context, a *attachment.Attachment) error {
	if a == nil {
		return errNilAttachmentProvided
	}

	model := fromAttachmentDomain(a)
	err := r.db.WithContext(ctx).
		Model(&AttachmentModel{}).
		Where("id = ?", a.ID).
		Select("*").
		Omit("id", "created_at").
		Updates(model).Error
	if err != nil {
		return fmt.Errorf("update attachment: %w", err)
	}
	return nil
}

func (r *AttachmentRepository) Delete(ctx context.Context, id int64) error {
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&AttachmentModel{}).Error
	if err != nil {
		return fmt.Errorf("delete attachment: %w", err)
	}
	return nil
}
