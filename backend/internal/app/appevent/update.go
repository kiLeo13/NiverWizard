package appevent

import (
	"context"
	"fmt"

	domainevent "niverwizard/internal/domain/event"
)

type UpdateUseCase struct {
	events *domainevent.Service
}

func NewUpdateUseCase(events *domainevent.Service) *UpdateUseCase {
	return &UpdateUseCase{events: events}
}

func (uc *UpdateUseCase) Execute(ctx context.Context, params *domainevent.UpdateParams) (*domainevent.Event, error) {
	updated, err := uc.events.Update(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("update event: %w", err)
	}
	return updated, nil
}
