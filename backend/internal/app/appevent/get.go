package appevent

import (
	"context"
	"fmt"
	domainevent "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/user"
)

type GalleryStorage struct {
	UsedBytes int64
	MaxBytes  int64
}

type GalleryStatus struct {
	Count int
	// Storage is nil when requester cannot upload.
	Storage *GalleryStorage
}

type EventView struct {
	Event   *domainevent.Event
	Gallery *GalleryStatus
}

type GetUseCase struct {
	events    *domainevent.Service
	userRepo  user.Repository
	eventRepo domainevent.Repository
}

func NewGetUseCase(events *domainevent.Service, userRepo user.Repository, eventRepo domainevent.Repository) *GetUseCase {
	return &GetUseCase{events: events, userRepo: userRepo, eventRepo: eventRepo}
}

func (uc *GetUseCase) Execute(ctx context.Context, in *domainevent.GetParams) (*EventView, error) {
	ev, err := uc.events.Get(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("get event by slug %s: %w", in.Slug, err)
	}

	count, err := uc.eventRepo.CountGalleryAttachments(ctx, ev.ID)
	if err != nil {
		return nil, fmt.Errorf("count gallery attachments: %w", err)
	}

	var storage *GalleryStorage
	if ev.AllowsUploads || ev.OwnerID == in.ActorID {
		bytes, err := uc.eventRepo.UsedStorageBytes(ctx, ev.ID)
		if err != nil {
			return nil, fmt.Errorf("calculate used bytes: %w", err)
		}
		var maxBytes int64
		if ev.MaxStorageBytes != nil {
			maxBytes = *ev.MaxStorageBytes
		}

		storage = &GalleryStorage{
			UsedBytes: bytes,
			MaxBytes:  maxBytes,
		}
	}
	return &EventView{
		Event: ev,
		Gallery: &GalleryStatus{
			Count:   count,
			Storage: storage,
		},
	}, nil
}
