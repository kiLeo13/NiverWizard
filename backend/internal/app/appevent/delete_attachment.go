package appevent

import (
	"context"
	"fmt"

	"niverwizard/internal/domain/attachment"
	domainevent "niverwizard/internal/domain/event"
)

type DeleteAttachmentInput struct {
	ActorID      int64
	Namespace    string
	Slug         string
	AttachmentID int64
}

type DeleteAttachmentUseCase struct {
	eventRepo  domainevent.Repository
	attService *attachment.Service
}

func NewDeleteAttachmentUseCase(eventRepo domainevent.Repository, attService *attachment.Service) *DeleteAttachmentUseCase {
	return &DeleteAttachmentUseCase{eventRepo: eventRepo, attService: attService}
}

func (uc *DeleteAttachmentUseCase) Execute(ctx context.Context, in *DeleteAttachmentInput) error {
	if in == nil {
		return attachment.ErrInvalidAttachment
	}

	ev, err := uc.eventRepo.FindByNamespaceAndSlug(ctx, in.Namespace, in.Slug)
	if err != nil {
		return fmt.Errorf("find attachment event: %w", err)
	}
	if ev.OwnerID != in.ActorID {
		return domainevent.ErrNotFound
	}

	linked, err := uc.eventRepo.HasAttachment(ctx, ev.ID, in.AttachmentID)
	if err != nil {
		return fmt.Errorf("check event attachment: %w", err)
	}
	if !linked {
		return domainevent.ErrNotFound
	}

	if err = uc.attService.Delete(ctx, in.AttachmentID); err != nil {
		return fmt.Errorf("delete event attachment: %w", err)
	}
	return nil
}
