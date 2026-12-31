package event

import (
	"context"
	"fmt"
	"niverwizard/internal/idgen"
	"niverwizard/internal/optional"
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

type GetParams struct {
	Namespace string
	Slug      string
	ActorID   int64
}

type DeleteParams struct {
	ActorID   int64
	Namespace string
	Slug      string
}

type MemberToggleParams struct {
	ActorID   int64
	Namespace string
	Slug      string
	MemberID  int64
}

type UpdateMemberParams struct {
	Namespace  string
	Slug       string
	RSVPStatus optional.Value[string]
	MemberID   int64
	ActorID    int64
}

func (u *UpdateMemberParams) isEmpty() bool {
	return !u.RSVPStatus.IsSet()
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
	maxStorage := MaxGalleryStorageBytes
	e := &Event{
		ID:              int64(id),
		OwnerID:         in.OwnerID,
		Slug:            in.Slug,
		Name:            in.Name,
		Overview:        nil,
		PlaylistURL:     in.PlaylistURL,
		IsDraft:         &in.IsDraft,
		MaxStorageBytes: &maxStorage,
		AllowsUploads:   in.AllowsUploads,
		StartsAt:        in.StartsAt,
		CreatedAt:       now,
		UpdatedAt:       now,
		Location:        in.Location,
	}

	created, err := s.repo.Create(ctx, e)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}
	return created, nil
}

func (s *Service) Update(ctx context.Context, params *UpdateParams) (*Event, error) {
	if err := validateUpdateParams(params); err != nil {
		return nil, err
	}

	ev, err := s.findOwnedEvent(ctx, params.ActorID, params.Namespace, params.LookupSlug)
	if err != nil {
		return nil, err
	}

	if err := s.applySlug(ctx, ev, params.Slug); err != nil {
		return nil, err
	}
	if err := applyDraftState(ev, params.IsDraft); err != nil {
		return nil, err
	}
	if err := applyUpdateFields(ev, params); err != nil {
		return nil, err
	}

	return s.persistUpdate(ctx, ev)
}

func validateUpdateParams(params *UpdateParams) error {
	if params == nil || !hasUpdateFields(params) {
		return ErrEmptyUpdate
	}
	if params.Slug.IsNil() ||
		params.Name.IsNil() ||
		params.IsDraft.IsNil() ||
		params.StartsAt.IsNil() {
		return ErrInvalidUpdate
	}

	if loc, ok := params.Location.Get(); ok && loc.Address == nil {
		return ErrInvalidUpdate
	}
	return nil
}

func (s *Service) findOwnedEvent(ctx context.Context, actorID int64, namespace, slug string) (*Event, error) {
	ev, err := s.repo.FindByNamespaceAndSlug(ctx, namespace, slug)
	if err != nil {
		return nil, fmt.Errorf("find event: %w", err)
	}
	if ev.OwnerID != actorID {
		return nil, ErrNotFound
	}
	return ev, nil
}

func (s *Service) applySlug(ctx context.Context, ev *Event, field optional.Value[string]) error {
	slug, ok := field.Get()
	if !ok || slug == ev.Slug {
		return nil
	}
	if !eventIsDraft(ev) {
		return ErrSlugRequiresDraft
	}

	exists, err := s.repo.HasEventWithSlug(ctx, ev.OwnerID, slug)
	if err != nil {
		return fmt.Errorf("check event slug: %w", err)
	}
	if exists {
		return ErrSlugUsed
	}
	ev.Slug = slug
	return nil
}

func applyDraftState(ev *Event, field optional.Value[bool]) error {
	draft, ok := field.Get()
	if !ok {
		return nil
	}
	if !eventIsDraft(ev) && draft {
		return ErrCannotRedraft
	}

	ev.IsDraft = &draft
	return nil
}

func applyUpdateFields(ev *Event, params *UpdateParams) error {
	if name, ok := params.Name.Get(); ok {
		ev.Name = name
	}
	if startsAt, ok := params.StartsAt.Get(); ok {
		ev.StartsAt = startsAt
	}
	if params.PlaylistURL.IsSet() {
		ev.PlaylistURL = sanitizePlaylistURL(params.PlaylistURL.Ptr())
	}
	if allowsUploads, ok := params.AllowsUploads.Get(); ok {
		ev.AllowsUploads = allowsUploads
	}
	if params.Location.IsSet() {
		ev.Location = params.Location.Ptr()
	}
	if params.Overview.IsSet() {
		ev.Overview = params.Overview.Ptr()
	}
	return nil
}

func sanitizePlaylistURL(value *string) *string {
	if value == nil {
		return nil
	}
	params := CreateParams{PlaylistURL: value}
	params.Sanitize()
	return params.PlaylistURL
}

func (s *Service) persistUpdate(ctx context.Context, ev *Event) (*Event, error) {
	now := time.Now().UTC()
	if !now.After(ev.UpdatedAt) {
		now = ev.UpdatedAt.Add(time.Millisecond)
	}
	ev.UpdatedAt = now

	if err := s.repo.Update(ctx, ev); err != nil {
		return nil, fmt.Errorf("update event: %w", err)
	}
	return ev, nil
}

func eventIsDraft(ev *Event) bool {
	return ev.IsDraft != nil && *ev.IsDraft
}

func hasUpdateFields(params *UpdateParams) bool {
	return params.Slug.IsSet() || params.Name.IsSet() || params.IsDraft.IsNil() ||
		params.PlaylistURL.IsSet() || params.StartsAt.IsSet() || params.Location.IsSet() || params.Overview.IsSet()
}

func (s *Service) Delete(ctx context.Context, params *DeleteParams) error {
	ev, err := s.repo.FindByNamespaceAndSlug(ctx, params.Namespace, params.Slug)
	if err != nil {
		return fmt.Errorf("find event: %w", err)
	}
	if ev.OwnerID != params.ActorID {
		return ErrNotFound
	}

	// Trusting the db with my life that `CASCADE` will do its job
	err = s.repo.DeleteByID(ctx, ev.ID)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, params *ListParams) (*ListResult, error) {
	includeDrafts := params.OwnerID == params.RequesterID
	list, err := s.repo.ListPresent(ctx, params.OwnerID, params.RequesterID, params.AfterID, params.Limit+1, includeDrafts)
	if err != nil {
		return nil, fmt.Errorf("fetch event list: %w", err)
	}

	for _, e := range list {
		if e.OwnerID != params.RequesterID {
			s.obfuscateFields(e)
		}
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

func (s *Service) Get(ctx context.Context, params *GetParams) (*Event, error) {
	ev, err := s.repo.FindByNamespaceAndSlug(ctx, params.Namespace, params.Slug)
	if err != nil {
		return nil, fmt.Errorf("find event: %w", err)
	}

	if ev.OwnerID == params.ActorID {
		return ev, nil
	}

	isMember, err := s.repo.ExistsEventMember(ctx, ev.ID, params.ActorID)
	if err != nil {
		return nil, fmt.Errorf("check event membership: %w", err)
	}
	if !isMember {
		return nil, ErrNotFound
	}

	if ev.IsDraft != nil && *ev.IsDraft {
		return nil, ErrNotFound
	}

	s.obfuscateFields(ev)
	return ev, nil
}

func (s *Service) AddMember(ctx context.Context, params *MemberToggleParams) error {
	ev, err := s.repo.FindByNamespaceAndSlug(ctx, params.Namespace, params.Slug)
	if err != nil {
		return fmt.Errorf("check event existence: %w", err)
	}
	if ev.OwnerID != params.ActorID {
		return ErrNotFound
	}

	if ev.IsDraft != nil && *ev.IsDraft {
		return ErrEventIsDraft
	}

	now := time.Now().UTC()
	isPast := ev.StartsAt.Before(now)
	role := s.resolveRole(isPast)
	m := &Member{
		EventID:    ev.ID,
		UserID:     params.MemberID,
		Role:       role,
		RSVPStatus: StatusPending,
		AddedAt:    now,
		UpdatedAt:  now,
	}

	err = s.repo.AddMemberSafe(ctx, m)
	if err != nil {
		return fmt.Errorf("add member event: %w", err)
	}
	return nil
}

func (s *Service) RemoveMember(ctx context.Context, params *MemberToggleParams) error {
	ev, err := s.repo.FindByNamespaceAndSlug(ctx, params.Namespace, params.Slug)
	if err != nil {
		return fmt.Errorf("check event existence: %w", err)
	}
	if ev.OwnerID != params.ActorID {
		return ErrNotFound
	}

	isMember, err := s.repo.ExistsEventMember(ctx, ev.ID, params.MemberID)
	if err != nil {
		return fmt.Errorf("check event membership: %w", err)
	}
	if !isMember {
		return ErrNotFound
	}

	err = s.repo.DeleteMember(ctx, ev.ID, params.MemberID)
	if err != nil {
		return fmt.Errorf("remove member event: %w", err)
	}
	return nil
}

func (s *Service) UpdateMember(ctx context.Context, params *UpdateMemberParams) (*Member, error) {
	if params == nil || params.isEmpty() {
		return nil, ErrEmptyUpdate
	}

	ev, err := s.repo.FindByNamespaceAndSlug(ctx, params.Namespace, params.Slug)
	if err != nil {
		return nil, fmt.Errorf("find event: %w", err)
	}

	if params.MemberID != params.ActorID && params.ActorID != ev.OwnerID {
		return nil, ErrMemberUpdateMember
	}

	m, err := s.repo.FindMemberByID(ctx, ev.ID, params.MemberID)
	if err != nil {
		return nil, fmt.Errorf("find event: %w", err)
	}

	now := time.Now().UTC()
	m.UpdatedAt = now
	if status, ok := params.RSVPStatus.Get(); ok {
		m.RSVPStatus = RSVPStatus(status)
	}

	err = s.repo.UpdateMember(ctx, m)
	if err != nil {
		return nil, fmt.Errorf("update member: %w", err)
	}
	return m, nil
}

func (s *Service) resolveRole(isPast bool) Role {
	if isPast {
		return RoleViewer
	}
	return RoleMember
}

func (s *Service) obfuscateFields(ev *Event) {
	if ev.Location != nil {
		ev.Location.IsSensitive = nil
	}

	// If normal members can upload files to the gallery,
	// then we allow them to see the storage status.
	if !ev.AllowsUploads {
		ev.MaxStorageBytes = nil
	}
	ev.IsDraft = nil
}
