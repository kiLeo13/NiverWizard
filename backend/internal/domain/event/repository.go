package event

import (
	"context"
	"time"
)

type Repository interface {
	Create(ctx context.Context, event *Event) (*Event, error)
	Update(ctx context.Context, event *Event) error
	UpdateMember(ctx context.Context, member *Member) error
	CountGalleryAttachments(ctx context.Context, eventID int64) (int, error)
	GalleryStats(ctx context.Context, eventID int64) (*GalleryStats, error)
	HasEventsWithinWindow(ctx context.Context, ownerID int64, startsAt time.Time, window time.Duration) (bool, error)
	HasEventWithSlug(ctx context.Context, ownerID int64, slug string) (bool, error)
	FindByOwnerAndSlug(ctx context.Context, ownerID int64, slug string) (*Event, error)
	ExistsEventMember(ctx context.Context, eventID, userID int64) (bool, error)
	ListPresent(ctx context.Context, ownerID, memberID, afterID int64, limit int, includeDrafts bool) ([]*Event, error)
	FindByID(ctx context.Context, eventID int64) (*Event, error)
	UsedStorageBytes(ctx context.Context, eventID int64) (int64, error)
	DeleteByID(ctx context.Context, eventID int64) error
	AddMemberSafe(ctx context.Context, member *Member) error
	DeleteMember(ctx context.Context, eventID, memberID int64) error
	FindMemberByID(ctx context.Context, eventID, memberID int64) (*Member, error)
	AddAttachment(ctx context.Context, eventID, attID, now int64) error
	FindByNamespaceAndSlug(ctx context.Context, namespace, slug string) (*Event, error)
	HasAttachment(ctx context.Context, eventID, attachmentID int64) (bool, error)
}
