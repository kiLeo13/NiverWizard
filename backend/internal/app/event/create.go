package event

import (
	"context"
	"fmt"
	"niverwizard/internal/domain/event"
	"time"
)

type CreateOutput struct {
	Event    *event.Event
	UserRole event.Role
}

type CreateInput struct {
	ActorID int64
	Params  *event.CreateParams
}

type CreateUseCase struct {
	events *event.Service
	repo   event.Repository
}

func NewCreateUseCase(events *event.Service, repo event.Repository) *CreateUseCase {
	return &CreateUseCase{events: events, repo: repo}
}

func (uc *CreateUseCase) Execute(ctx context.Context, in *CreateInput) (*CreateOutput, error) {
	hasNearby, err := uc.repo.HasEventsWithinWindow(ctx, in.ActorID, in.Params.StartsAt, 7*24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("check nearby events: %w", err)
	}
	if hasNearby {
		return nil, ErrEventsTooClose
	}

	ev, err := uc.events.Create(ctx, in.Params)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}

	return &CreateOutput{
		Event:    ev,
		UserRole: event.RoleOwner,
	}, nil
}
