package attachment

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"niverwizard/internal/idgen"
	"path/filepath"
	"strings"
	"time"
)

type UploadParams struct {
	UploadedBy  int64
	Filename    string
	ContentType string
	SizeBytes   int64
	Compartment string
	ExifStatus  ExifStatus
	Reader      io.Reader
}

type Service struct {
	repo   Repository
	store  Blobstore
	ids    idgen.Generator
	logger *slog.Logger
}

func NewService(repo Repository, store Blobstore, ids idgen.Generator, logger *slog.Logger) *Service {
	return &Service{
		repo:   repo,
		store:  store,
		ids:    ids,
		logger: logger,
	}
}

func (s *Service) Upload(ctx context.Context, in *UploadParams) (*Attachment, error) {
	if in == nil || in.Reader == nil || in.SizeBytes <= 0 {
		return nil, ErrInvalidAttachment
	}

	filename := filepath.Base(strings.TrimSpace(in.Filename))
	if filename == "" || filename == "." || filename == string(filepath.Separator) {
		return nil, ErrInvalidAttachment
	}
	if len(filename) > maxFilenameLength {
		return nil, ErrFilenameTooLong
	}

	mediaType, err := normalizeContentType(in.ContentType)
	if err != nil {
		return nil, err
	}

	reader, err := inspectUpload(in.Reader, in.SizeBytes, mediaType)
	if err != nil {
		return nil, err
	}

	validator := newMediaValidator(mediaType)
	if validator != nil {
		reader = &validatingReader{r: reader, v: validator}
	}

	id := s.ids.NewID()
	ext := strings.ToLower(filepath.Ext(filename))
	key := fmt.Sprintf("%s/%d%s", in.Compartment, id, ext)

	res, err := s.store.Put(ctx, key, reader, in.SizeBytes, mediaType)
	if err != nil {
		return nil, fmt.Errorf("upload to blobstore: %w", err)
	}

	if err := validatePutResult(res, in.SizeBytes); err != nil {
		s.cleanupBlob(ctx, key)
		return nil, err
	}

	if validator != nil {
		if err := validator.Finish(); err != nil {
			s.cleanupBlob(ctx, key)
			return nil, err
		}
	}

	now := time.Now().UTC()
	att := &Attachment{
		ID:          int64(id),
		UploadedBy:  in.UploadedBy,
		Name:        filename,
		StorageKey:  key,
		ContentType: mediaType,
		SizeBytes:   res.SizeBytes,
		ExifStatus:  in.ExifStatus,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if att, err = s.repo.Create(ctx, att); err != nil {
		s.cleanupBlob(ctx, key)
		return nil, fmt.Errorf("save attachment: %w", err)
	}
	return att, nil
}

func validatePutResult(res *PutResult, expectedSize int64) error {
	if res == nil || res.SizeBytes <= 0 {
		return ErrUploadIncomplete
	}
	if res.SizeBytes < expectedSize {
		return ErrContentLengthTooLarge
	}
	if res.SizeBytes > expectedSize {
		return ErrContentLengthTooSmall
	}
	return nil
}

func (s *Service) cleanupBlob(ctx context.Context, key string) {
	delCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	if delErr := s.store.Delete(delCtx, key); delErr != nil {
		s.logger.Error("cleanup orphaned blob failed", "key", key, "error", delErr)
	}
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	att, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("find attachment: %w", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete attachment from DB: %w", err)
	}

	if err := s.store.Delete(ctx, att.StorageKey); err != nil {
		return fmt.Errorf("delete attachment from blobstore: %w", err)
	}
	return nil
}
