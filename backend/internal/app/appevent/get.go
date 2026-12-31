package appevent

import (
	"context"
	"fmt"
	domainevent "niverwizard/internal/domain/event"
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
	eventRepo domainevent.Repository
}

func NewGetUseCase(events *domainevent.Service, eventRepo domainevent.Repository) *GetUseCase {
	return &GetUseCase{events: events, eventRepo: eventRepo}
}

func (uc *GetUseCase) Execute(ctx context.Context, in *domainevent.GetParams) (*EventView, error) {
	ev, err := uc.events.Get(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("get event by slug %s: %w", in.Slug, err)
	}

	stats, err := uc.eventRepo.GalleryStats(ctx, ev.ID)
	if err != nil {
		return nil, fmt.Errorf("count gallery attachments: %w", err)
	}

	var storage *GalleryStorage
	if ev.AllowsUploads || ev.OwnerID == in.ActorID {
		var maxBytes int64
		if ev.MaxStorageBytes != nil {
			maxBytes = *ev.MaxStorageBytes
		}

		storage = &GalleryStorage{
			UsedBytes: stats.UsedBytes,
			MaxBytes:  maxBytes,
		}
	}
	return &EventView{
		Event: ev,
		Gallery: &GalleryStatus{
			Count:   stats.Count,
			Storage: storage,
		},
	}, nil
}
