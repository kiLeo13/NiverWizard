package appevent

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"niverwizard/internal/domain/attachment"
	"niverwizard/internal/domain/event"
	"time"
)

type UploadInput struct {
	ActorID     int64
	Namespace   string
	Slug        string
	Filename    string
	ContentType string
	SizeBytes   int64
	Reader      io.Reader
}

type UploadUseCase struct {
	eventRepo event.Repository
	service   *attachment.Service
	logger    *slog.Logger
}

func NewUploadUseCase(
	eventRepo event.Repository,
	service *attachment.Service,
	logger *slog.Logger,
) *UploadUseCase {
	return &UploadUseCase{
		eventRepo: eventRepo,
		service:   service,
		logger:    logger,
	}
}

func (uc *UploadUseCase) Execute(ctx context.Context, in *UploadInput) (*attachment.Attachment, error) {
	if in == nil || in.SizeBytes <= 0 {
		return nil, attachment.ErrInvalidAttachment
	}

	ev, err := uc.eventRepo.FindByNamespaceAndSlug(ctx, in.Namespace, in.Slug)
	if err != nil {
		return nil, fmt.Errorf("find upload event: %w", err)
	}

	if err := uc.checkPermission(ctx, ev, in.ActorID); err != nil {
		return nil, err
	}

	usedBytes, err := uc.eventRepo.UsedStorageBytes(ctx, ev.ID)
	if err != nil {
		return nil, fmt.Errorf("get used event storage: %w", err)
	}

	maxBytes := int64(0)
	if ev.MaxStorageBytes != nil {
		maxBytes = *ev.MaxStorageBytes
	}
	if usedBytes > maxBytes || in.SizeBytes > maxBytes-usedBytes { // avoid overflows
		return nil, ErrStorageLimitExceeded
	}

	att, err := uc.service.Upload(ctx, &attachment.UploadParams{
		UploadedBy:  in.ActorID,
		Filename:    in.Filename,
		ContentType: in.ContentType,
		SizeBytes:   in.SizeBytes,
		Compartment: fmt.Sprintf("events/%d", ev.ID),
		ExifStatus:  attachment.StatusPending,
		Reader:      in.Reader,
	})
	if err != nil {
		return nil, fmt.Errorf("upload attachment: %w", err)
	}

	now := time.Now().UTC().UnixMilli()
	if err = uc.eventRepo.AddAttachment(ctx, ev.ID, att.ID, now); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		if delErr := uc.service.Delete(cleanupCtx, att.ID); delErr != nil {
			uc.logger.Error("cleanup unlinked attachment failed",
				"att_id", att.ID, "event_id", ev.ID, "error", delErr)
		}
		return nil, fmt.Errorf("attach to event: %w", err)
	}
	return att, nil
}

func (uc *UploadUseCase) checkPermission(ctx context.Context, ev *event.Event, actorID int64) error {
	if ev.OwnerID == actorID {
		return nil
	}

	if !ev.AllowsUploads {
		return event.ErrNotFound
	}

	isMember, err := uc.eventRepo.ExistsEventMember(ctx, ev.ID, actorID)
	if err != nil {
		return fmt.Errorf("check event membership: %w", err)
	}
	if !isMember {
		return event.ErrNotFound
	}
	return nil
}
