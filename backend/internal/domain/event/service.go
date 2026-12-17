package event

import (
	"context"
	"fmt"
	"niverwizard/internal/idgen"
	"time"
)

type Service struct {
	repo Repository
	ids  idgen.Generator
}

func NewService(repo Repository, ids idgen.Generator) *Service {
	return &Service{repo: repo, ids: ids}
}

func (s *Service) Create(ctx context.Context, in *CreateParams) (*Event, error) {
	in.Sanitize()

	id := s.ids.NewID()
	now := time.Now().UTC()
	e := &Event{
		ID:          int64(id),
		OwnerID:     in.OwnerID,
		Slug:        in.Slug,
		Name:        in.Name,
		Overview:    nil,
		PlaylistURL: in.PlaylistURL,
		IsDraft:     &in.IsDraft,
		StartsAt:    in.StartsAt,
		CreatedAt:   now,
		UpdatedAt:   now,
		Location:    in.Location,
	}

	created, err := s.repo.Create(ctx, e)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}
	return created, nil
}
