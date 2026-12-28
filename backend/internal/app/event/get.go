package event

import (
	"context"
	"fmt"
	domainevent "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/user"
)

type GetInput struct {
	Namespace string
	Slug      string
	ActorID   int64
}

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

func (uc *GetUseCase) Execute(ctx context.Context, in *GetInput) (*GetOutput, error) {
	owner, err := uc.userRepo.FindByUsername(ctx, in.Namespace)
	if err != nil {
		return nil, fmt.Errorf("find user by username %s: %w", in.Namespace, err)
	}

	ev, err := uc.events.Get(ctx, &domainevent.GetParams{
		Slug:    in.Slug,
		OwnerID: owner.ID,
		ActorID: in.ActorID,
	})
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
