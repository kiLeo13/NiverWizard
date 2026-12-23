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

type GetUseCase struct {
	events   *domainevent.Service
	userRepo user.Repository
}

func NewGetUseCase(events *domainevent.Service, userRepo user.Repository) *GetUseCase {
	return &GetUseCase{events: events, userRepo: userRepo}
}

func (uc *GetUseCase) Execute(ctx context.Context, in *GetInput) (*domainevent.Event, error) {
	owner, err := uc.userRepo.FindByUsername(ctx, in.Namespace)
	if err != nil {
		return nil, fmt.Errorf("find user by username %s: %w", in.Namespace, err)
	}

	return uc.events.Get(ctx, &domainevent.GetParams{
		Slug:    in.Slug,
		OwnerID: owner.ID,
		ActorID: in.ActorID,
	})
}
