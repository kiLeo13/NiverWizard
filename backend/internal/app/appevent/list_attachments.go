package appevent

import (
	"context"
	"fmt"

	"niverwizard/internal/domain/attachment"
	domainevent "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/user"
)

type ListAttachmentsInput struct {
	Namespace   string
	EventSlug   string
	Limit       int
	AfterID     int64
	RequesterID int64
}

type ListAttachmentsOutput struct {
	Attachments []*attachment.Attachment
	HasMore     bool
}

type ListAttachmentsUseCase struct {
	events      domainevent.Repository
	users       user.Repository
	attachments attachment.Repository
}

func NewListAttachmentsUseCase(
	eventRepo domainevent.Repository,
	userRepo user.Repository,
	attachments attachment.Repository,
) *ListAttachmentsUseCase {
	return &ListAttachmentsUseCase{events: eventRepo, users: userRepo, attachments: attachments}
}

func (uc *ListAttachmentsUseCase) Execute(ctx context.Context, in *ListAttachmentsInput) (*ListAttachmentsOutput, error) {
	owner, err := uc.users.FindByUsername(ctx, in.Namespace)
	if err != nil {
		return nil, fmt.Errorf("find attachment event namespace: %w", err)
	}

	ev, err := uc.events.FindByOwnerAndSlug(ctx, owner.ID, in.EventSlug)
	if err != nil {
		return nil, fmt.Errorf("find event for attachments: %w", err)
	}

	isMember, err := uc.isMember(ctx, ev, in.RequesterID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, domainevent.ErrNotFound
	}

	items, err := uc.attachments.ListByEvent(ctx, ev.ID, in.Limit+1, in.AfterID)
	if err != nil {
		return nil, fmt.Errorf("list event attachments: %w", err)
	}

	hasMore := len(items) > in.Limit
	if hasMore {
		items = items[:in.Limit]
	}

	return &ListAttachmentsOutput{
		Attachments: items,
		HasMore:     hasMore,
	}, nil
}

func (uc *ListAttachmentsUseCase) isMember(ctx context.Context, ev *domainevent.Event, requesterID int64) (bool, error) {
	if ev.OwnerID == requesterID {
		return true, nil
	}

	isMember, err := uc.events.ExistsEventMember(ctx, ev.ID, requesterID)
	if err != nil {
		return false, fmt.Errorf("check event membership: %w", err)
	}
	return isMember, nil
}
