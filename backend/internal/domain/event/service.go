package event

import (
	"context"
	"fmt"
	"niverwizard/internal/idgen"
	"time"
)

type ListParams struct {
	Namespace   string
	OwnerID     int64
	RequesterID int64
	Limit       int
	AfterID     int64
}

type ListResult struct {
	Events  []*Event
	HasMore bool
}

type MemberToggleParams struct {
	ActorID  int64
	EventID  int64
	MemberID int64
}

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

func (s *Service) Delete(ctx context.Context, actorID, eventID int64) error {
	ev, err := s.repo.FindByID(ctx, eventID)
	if err != nil {
		return fmt.Errorf("find event: %w", err)
	}
	if ev.OwnerID != actorID {
		return ErrNotFound
	}

	err = s.repo.DeleteByID(ctx, ev.ID)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, params *ListParams) (*ListResult, error) {
	includeDrafts := params.OwnerID == params.RequesterID
	list, err := s.repo.List(ctx, params.OwnerID, params.AfterID, params.Limit+1, includeDrafts)
	if err != nil {
		return nil, fmt.Errorf("fetch event list: %w", err)
	}

	for _, e := range list {
		if e.OwnerID == params.RequesterID {
			continue
		}

		// Hiding some fields
		if e.Location != nil {
			e.Location.IsSensitive = nil
		}

		e.IsDraft = nil
	}

	hasMore := len(list) > params.Limit
	if hasMore {
		list = list[:params.Limit]
	}
	return &ListResult{
		Events:  list,
		HasMore: hasMore,
	}, nil
}

func (s *Service) AddMember(ctx context.Context, params *MemberToggleParams) error {
	ev, err := s.repo.FindByID(ctx, params.EventID)
	if err != nil {
		return fmt.Errorf("check event existence: %w", err)
	}
	if !s.canMember(ev, params) {
		return ErrNotFound
	}

	now := time.Now().UTC()
	m := &Member{
		EventID:    ev.ID,
		UserID:     params.MemberID,
		Role:       RoleMember,
		RSVPStatus: StatusPending,
		AddedAt:    now,
	}

	err = s.repo.AddMemberSafe(ctx, m)
	if err != nil {
		return fmt.Errorf("add member event: %w", err)
	}
	return nil
}

func (s *Service) RemoveMember(ctx context.Context, params *MemberToggleParams) error {
	ev, err := s.repo.FindByID(ctx, params.EventID)
	if err != nil {
		return fmt.Errorf("check event existence: %w", err)
	}
	if !s.canMember(ev, params) {
		return ErrNotFound
	}

	isMember, err := s.repo.ExistsEventMember(ctx, params.EventID, params.MemberID)
	if err != nil {
		return fmt.Errorf("check event membership: %w", err)
	}
	if !isMember {
		return ErrNotFound
	}

	err = s.repo.DeleteMember(ctx, params.EventID, params.MemberID)
	if err != nil {
		return fmt.Errorf("remove member event: %w", err)
	}
	return nil
}

func (s *Service) canMember(ev *Event, params *MemberToggleParams) bool {
	return ev.IsDraft != nil &&
		!*ev.IsDraft &&
		ev.OwnerID == params.ActorID
}
