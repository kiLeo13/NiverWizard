package appevent

import (
	"context"
	"fmt"

	domainevent "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/user"
)

type ListUseCase struct {
	events *domainevent.Service
	users  user.Repository
}

func NewListUseCase(events *domainevent.Service, users user.Repository) *ListUseCase {
	return &ListUseCase{events: events, users: users}
}

func (uc *ListUseCase) Execute(ctx context.Context, params *domainevent.ListParams) (*domainevent.ListResult, error) {
	owner, err := uc.users.FindByUsername(ctx, params.Namespace)
	if err != nil {
		return nil, fmt.Errorf("find namespace owner: %w", err)
	}

	params.OwnerID = owner.ID
	result, err := uc.events.List(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list namespace events: %w", err)
	}
	return result, nil
}
