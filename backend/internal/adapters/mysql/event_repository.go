package mysql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	appevent "niverwizard/internal/app/appevent"
	"niverwizard/internal/domain/event"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, e *event.Event) (*event.Event, error) {
	if e == nil {
		return nil, errNilEventProvided
	}

	model, err := fromEventDomain(e)
	if err != nil {
		return nil, fmt.Errorf("map event to model: %w", err)
	}
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, fmt.Errorf("persist event: %w", err)
	}

	created, err := model.toDomain()
	if err != nil {
		return nil, fmt.Errorf("map event to domain: %w", err)
	}
	return created, nil
}

func (r *EventRepository) Update(ctx context.Context, e *event.Event) error {
	if e == nil {
		return errNilEventProvided
	}

	model, err := fromEventDomain(e)
	if err != nil {
		return fmt.Errorf("map event to model: %w", err)
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&eventModel{}).
			Where("id = ?", model.ID).
			Omit(clause.Associations).
			Select("*").
			Updates(model)
		if result.Error != nil {
			return fmt.Errorf("persist event update: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return event.ErrNotFound
		}

		if model.Location == nil {
			if err := tx.Where("event_id = ?", model.ID).Delete(&eventLocationModel{}).Error; err != nil {
				return fmt.Errorf("clear event location: %w", err)
			}
			return nil
		}

		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "event_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"is_sensitive", "name", "city", "state", "street", "neighborhood", "number", "zip_code", "latitude", "longitude",
			}),
		}).Create(model.Location).Error; err != nil {
			return fmt.Errorf("persist event location: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("update event: %w", err)
	}
	return nil
}

func (r *EventRepository) UpdateMember(ctx context.Context, m *event.Member) error {
	if m == nil {
		return errNilEventProvided
	}

	model := fromEventMemberDomain(m)
	err := r.db.WithContext(ctx).
		Model(&eventMemberModel{}).
		Where("event_id = ? AND user_id = ?", m.EventID, m.UserID).
		Select("*").
		Omit("id", "added_at").
		Updates(model).Error
	if err != nil {
		return fmt.Errorf("update event member: %w", err)
	}
	return nil
}

func (r *EventRepository) HasEventsWithinWindow(ctx context.Context, ownerID int64, startsAt time.Time, window time.Duration) (bool, error) {
	if window < 0 {
		window = -window
	}

	from := startsAt.Add(-window)
	to := startsAt.Add(window)

	var exists int
	err := r.db.WithContext(ctx).
		Model(&eventModel{}).
		Select("1").
		Where("owner_id = ? AND starts_at >= ? AND starts_at <= ?", ownerID, from, to).
		Limit(1).
		Scan(&exists).Error
	if err != nil {
		return false, fmt.Errorf("check event within window: %w", err)
	}
	return exists == 1, nil
}

func (r *EventRepository) HasEventWithSlug(ctx context.Context, ownerID int64, slug string) (bool, error) {
	var exists int
	err := r.db.WithContext(ctx).
		Model(&eventModel{}).
		Select("1").
		Where("slug = ? AND owner_id = ?", slug, ownerID).
		Limit(1).
		Scan(&exists).Error
	if err != nil {
		return false, fmt.Errorf("check event with slug: %w", err)
	}
	return exists == 1, nil
}

func (r *EventRepository) FindByOwnerAndSlug(ctx context.Context, ownerID int64, slug string) (*event.Event, error) {
	var model eventModel
	err := r.db.WithContext(ctx).
		Where("owner_id = ? AND slug = ?", ownerID, slug).
		Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, event.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find event by owner and slug: %w", err)
	}

	found, err := model.toDomain()
	if err != nil {
		return nil, fmt.Errorf("map event to domain: %w", err)
	}
	return found, nil
}

func (r *EventRepository) ExistsEventMember(ctx context.Context, eventID, userID int64) (bool, error) {
	var exists int
	err := r.db.WithContext(ctx).
		Model(&eventMemberModel{}).
		Select("1").
		Where("event_id = ? AND user_id = ?", eventID, userID).
		Limit(1).
		Scan(&exists).Error
	if err != nil {
		return false, fmt.Errorf("check event member existence: %w", err)
	}
	return exists == 1, nil
}

func (r *EventRepository) CountGalleryAttachments(ctx context.Context, eventID int64) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&eventAttachmentModel{}).
		Where("event_id = ?", eventID).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count gallery attachments: %w", err)
	}
	return int(count), nil
}

func (r *EventRepository) GalleryStats(ctx context.Context, eventID int64) (*event.GalleryStats, error) {
	var row struct {
		Count     int   `gorm:"column:count"`
		UsedBytes int64 `gorm:"column:used_bytes"`
	}

	err := r.db.WithContext(ctx).
		Table("event_attachments ea").
		Select("COUNT(*) as count, COALESCE(SUM(a.size_bytes), 0) AS used_bytes").
		Joins("INNER JOIN attachments a ON a.id = ea.attachment_id").
		Where("ea.event_id = ?", eventID).
		Scan(&row).Error
	if err != nil {
		return nil, fmt.Errorf("get gallery stats for event %d: %w", eventID, err)
	}
	return &event.GalleryStats{
		Count:     row.Count,
		UsedBytes: row.UsedBytes,
	}, nil
}

func (r *EventRepository) ListPresent(ctx context.Context, ownerID, memberID, afterID int64, limit int, includeDrafts bool) ([]*event.Event, error) {
	isMemberSubquery := r.db.
		Table("event_members em").
		Select("1").
		Where("em.event_id = e.id AND em.user_id = ?", memberID)

	query := r.db.WithContext(ctx).
		Table("events e").
		Select("e.*").
		Preload("Location").
		Where("e.id > ?", afterID).
		Where("e.owner_id = ?", ownerID).
		Where("(e.owner_id = ? OR EXISTS (?))", ownerID, isMemberSubquery)

	if !includeDrafts {
		query = query.Where("e.is_draft = ?", false)
	}

	var models []*eventModel
	if err := query.Order("e.id ASC").Limit(limit).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}

	events := make([]*event.Event, len(models))
	for i, model := range models {
		var err error
		events[i], err = model.toDomain()
		if err != nil {
			return nil, fmt.Errorf("map event to domain: %w", err)
		}
	}
	return events, nil
}

func (r *EventRepository) FindByID(ctx context.Context, eventID int64) (*event.Event, error) {
	var model eventModel
	err := r.db.WithContext(ctx).
		Preload("Location").
		Where("id = ?", eventID).
		Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, event.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find event by id: %w", err)
	}

	found, err := model.toDomain()
	if err != nil {
		return nil, fmt.Errorf("map event to domain: %w", err)
	}
	return found, nil
}

func (r *EventRepository) DeleteByID(ctx context.Context, eventID int64) error {
	err := r.db.WithContext(ctx).
		Where("id = ?", eventID).
		Delete(&eventModel{}).Error
	if err != nil {
		return fmt.Errorf("delete event by id: %w", err)
	}
	return nil
}

func (r *EventRepository) AddMemberSafe(ctx context.Context, member *event.Member) error {
	model := fromEventMemberDomain(member)

	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "event_id"}, {Name: "user_id"}},
			DoNothing: true,
		}).
		Create(&model).Error
	if err != nil {
		return fmt.Errorf("add event member: %w", err)
	}
	return nil
}

func (r *EventRepository) ListMembers(ctx context.Context, eventID int64) ([]*appevent.MemberView, error) {
	var models []*eventMemberModel
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("event_id = ?", eventID).
		Order("id ASC").
		Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("list event members: %w", err)
	}

	views := make([]*appevent.MemberView, len(models))
	for i := range models {
		views[i], err = models[i].toMemberListView()
		if err != nil {
			return nil, fmt.Errorf("map event member to list view: %w", err)
		}
	}
	return views, nil
}

func (r *EventRepository) DeleteMember(ctx context.Context, eventID, memberID int64) error {
	err := r.db.WithContext(ctx).
		Where("event_id = ? AND user_id = ?", eventID, memberID).
		Delete(&eventMemberModel{}).Error
	if err != nil {
		return fmt.Errorf("delete event member: %w", err)
	}
	return nil
}

func (r *EventRepository) UsedStorageBytes(ctx context.Context, eventID int64) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).
		Table("event_attachments ea").
		Select("COALESCE(SUM(a.size_bytes), 0)").
		Joins("INNER JOIN attachments a ON a.id = ea.attachment_id").
		Where("ea.event_id = ?", eventID).
		Scan(&total).Error
	if err != nil {
		return 0, fmt.Errorf("sum used storage bytes for event %d: %w", eventID, err)
	}
	return total, nil
}

func (r *EventRepository) FindByNamespaceAndSlug(ctx context.Context, namespace, slug string) (*event.Event, error) {
	var model eventModel
	err := r.db.WithContext(ctx).
		Model(&eventModel{}).
		Select("events.*").
		Joins("INNER JOIN users u ON u.id = events.owner_id").
		Where("u.username = ? AND events.slug = ? AND u.deleted_at IS NULL", namespace, slug).
		Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, event.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find event %s/%s: %w", namespace, slug, err)
	}
	return model.toDomain()
}

func (r *EventRepository) AddAttachment(ctx context.Context, eventID, attID, now int64) error {
	link := &eventAttachmentModel{
		EventID:      eventID,
		AttachmentID: attID,
		CreatedAt:    now,
	}

	if err := r.db.WithContext(ctx).Create(link).Error; err != nil {
		return fmt.Errorf("link attachment %d to event %d: %w", attID, eventID, err)
	}
	return nil
}

func (r *EventRepository) HasAttachment(ctx context.Context, eventID, attachmentID int64) (bool, error) {
	var exists int
	err := r.db.WithContext(ctx).
		Model(&eventAttachmentModel{}).
		Select("1").
		Where("event_id = ? AND attachment_id = ?", eventID, attachmentID).
		Limit(1).
		Scan(&exists).Error
	if err != nil {
		return false, fmt.Errorf("check attachment %d on event %d: %w", attachmentID, eventID, err)
	}
	return exists == 1, nil
}

func (r *EventRepository) FindMemberByID(ctx context.Context, eventID, memberID int64) (*event.Member, error) {
	var model eventMemberModel
	err := r.db.WithContext(ctx).
		Where("event_id = ? AND user_id = ?", eventID, memberID).
		Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, event.ErrMemberNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find member by id: %w", err)
	}
	return model.toDomain(), nil
}
