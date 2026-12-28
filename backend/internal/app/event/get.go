package event

import (
	"context"
	"fmt"
	domainevent "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/user"
)

type GetOutput struct {
	Event            *domainevent.Event
	GalleryUsedBytes *int64
}

type GetUseCase struct {
	events    *domainevent.Service
	userRepo  user.Repository
	eventRepo domainevent.Repository
}

func NewGetUseCase(events *domainevent.Service, userRepo user.Repository, eventRepo domainevent.Repository) *GetUseCase {
	return &GetUseCase{events: events, userRepo: userRepo, eventRepo: eventRepo}
}

func (uc *GetUseCase) Execute(ctx context.Context, in *domainevent.GetParams) (*GetOutput, error) {
	ev, err := uc.events.Get(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("get event by slug %s: %w", in.Slug, err)
	}

	var usedBytes *int64
	if ev.AllowsUploads || ev.OwnerID == in.ActorID {
		bytes, err := uc.eventRepo.UsedStorageBytes(ctx, ev.ID)
		if err != nil {
			return nil, fmt.Errorf("calculate used bytes: %w", err)
		}
		usedBytes = &bytes
	}
	return &GetOutput{
		Event:            ev,
		GalleryUsedBytes: usedBytes,
	}, nil
}
