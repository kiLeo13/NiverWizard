package attachment

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"niverwizard/internal/domain/attachment"
	"time"
)

type ExtractExifUseCase struct {
	repo      attachment.Repository
	store     attachment.Blobstore
	extractor attachment.MetadataExtractor
	logger    *slog.Logger
}

func NewExtractExifUseCase(
	repo attachment.Repository,
	store attachment.Blobstore,
	extractor attachment.MetadataExtractor,
	logger *slog.Logger,
) *ExtractExifUseCase {
	return &ExtractExifUseCase{
		repo:      repo,
		store:     store,
		extractor: extractor,
		logger:    logger,
	}
}

func (uc *ExtractExifUseCase) Execute(ctx context.Context, batchSize int) error {
	pending, err := uc.repo.ListPendingExif(ctx, batchSize)
	if err != nil {
		return fmt.Errorf("fetch pending attachments: %w", err)
	}

	for _, att := range pending {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := uc.processOne(ctx, att); err != nil {
			uc.logger.Warn("exif extraction skipped", "attachment_id", att.ID, "error", err)
		}
	}
	return nil
}

func (uc *ExtractExifUseCase) processOne(ctx context.Context, att *attachment.Attachment) error {
	now := time.Now().UTC()
	if att.SizeBytes <= 0 {
		att.UpdatedAt = now
		att.ExifStatus = attachment.StatusFailed
		return uc.repo.Update(ctx, att)
	}

	ra, closer, err := uc.store.OpenReaderAt(ctx, att.StorageKey, att.SizeBytes)
	if err != nil {
		return fmt.Errorf("open reader: %w", err)
	}
	defer closer.Close()

	sr := io.NewSectionReader(ra, 0, att.SizeBytes)
	ex, err := uc.extractor.Extract(sr)
	switch {
	case err == nil:
		att.Exif.CameraMake = ex.CameraMake
		att.Exif.CameraModel = ex.CameraModel
		att.Exif.LensModel = ex.LensModel
		att.Exif.FocalLength = ex.FocalLength
		att.Exif.Aperture = ex.Aperture
		att.Exif.ShutterSpeed = ex.ShutterSpeed
		att.Exif.ISO = ex.ISO
		att.Exif.TakenAt = ex.TakenAt
		att.ExifStatus = attachment.StatusDone
	case errors.Is(err, attachment.ErrNoExifMetadata):
		att.ExifStatus = attachment.StatusDone
	default:
		uc.logger.Warn("exif decode failed", "attachment_id", att.ID, "error", err)
		att.ExifStatus = attachment.StatusFailed
	}

	if err := uc.repo.Update(ctx, att); err != nil {
		return fmt.Errorf("flush attachment exif metadata update: %w", err)
	}
	return nil
}
