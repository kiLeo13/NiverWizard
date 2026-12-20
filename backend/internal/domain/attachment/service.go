package attachment

import (
	"context"
	"fmt"
	"io"
	"niverwizard/internal/idgen"
	"path/filepath"
	"strings"
	"time"
)

type UploadInput struct {
	UploadedBy  int64
	Filename    string
	ContentType string
	SizeBytes   int64
	Compartment string
	Reader      io.Reader
}

type Service struct {
	repo  Repository
	store Blobstore
	ids   idgen.Generator
}

func NewService(repo Repository, store Blobstore, ids idgen.Generator) *Service {
	return &Service{
		repo:  repo,
		store: store,
		ids:   ids,
	}
}

func (s *Service) Upload(ctx context.Context, in *UploadInput) (*Attachment, error) {
	if in == nil || in.Reader == nil || in.Filename == "" {
		return nil, ErrInvalidAttachment
	}

	id := s.ids.NewID()
	ext := strings.ToLower(filepath.Ext(in.Filename))
	key := fmt.Sprintf("%s/%d%s", in.Compartment, id, ext)

	res, err := s.store.Put(ctx, key, in.Reader, in.SizeBytes, in.ContentType)
	if err != nil {
		return nil, fmt.Errorf("upload to blobstore: %w", err)
	}

	now := time.Now().UTC()
	att := &Attachment{
		ID:          int64(id),
		UploadedBy:  in.UploadedBy,
		Name:        filepath.Base(in.Filename),
		StorageKey:  key,
		ContentType: in.ContentType,
		SizeBytes:   res.SizeBytes,
		ExifStatus:  StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if att, err = s.repo.Create(ctx, att); err != nil {
		go s.store.Delete(context.Background(), key)
		return nil, fmt.Errorf("save attachment: %w", err)
	}
	return att, nil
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
