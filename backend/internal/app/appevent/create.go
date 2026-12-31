package appevent

import (
	"context"
	"fmt"
	"niverwizard/internal/domain/event"
	"time"
)

type CreateUseCase struct {
	events *event.Service
	repo   event.Repository
}

func NewCreateUseCase(events *event.Service, repo event.Repository) *CreateUseCase {
	return &CreateUseCase{events: events, repo: repo}
}

func (uc *CreateUseCase) Execute(ctx context.Context, in *event.CreateParams) (*EventView, error) {
	exists, err := uc.repo.HasEventWithSlug(ctx, in.OwnerID, in.Slug)
	if err != nil {
		return nil, fmt.Errorf("check slug usage: %w", err)
	}
	if exists {
		return nil, ErrSlugUsed
	}

	hasNearby, err := uc.repo.HasEventsWithinWindow(ctx, in.OwnerID, in.StartsAt, 7*24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("check nearby events: %w", err)
	}
	if hasNearby {
		return nil, ErrEventsTooClose
	}

	ev, err := uc.events.Create(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}
	return &EventView{
		Event:   ev,
		IsOwner: true,
		Gallery: &GalleryStatus{
			Count: 0,
			Storage: &GalleryStorage{
				UsedBytes: 0,
				MaxBytes:  ev.MaxStorageBytes,
			},
		},
	}, nil
}
