package local

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"niverwizard/internal/config"
	"niverwizard/internal/domain/attachment"
	"os"
	"path/filepath"
	"strings"
)

type Store struct {
	baseDir string
}

func New(cfg config.BlobStoreConfig) (*Store, error) {
	if cfg.LocalPath == "" {
		return nil, ErrEmptyLocalPath
	}

	absBase, err := filepath.Abs(cfg.LocalPath)
	if err != nil {
		return nil, fmt.Errorf("resolve local blobstore path: %w", err)
	}

	if err := os.MkdirAll(absBase, 0o755); err != nil {
		return nil, fmt.Errorf("create local blobstore directory: %w", err)
	}
	return &Store{baseDir: absBase}, nil
}

func (s *Store) Put(ctx context.Context, key string, r io.Reader, _ int64, _ string) (*attachment.PutResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	target, err := s.resolvePath(key)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return nil, fmt.Errorf("create parent dir for %q: %w", key, err)
	}

	f, err := os.Create(target)
	if err != nil {
		return nil, fmt.Errorf("create file for %q: %w", key, err)
	}

	n, err := io.Copy(f, r)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(target)
		return nil, fmt.Errorf("write file for %q: %w", key, err)
	}
	return &attachment.PutResult{SizeBytes: n}, nil
}

func (s *Store) OpenReaderAt(ctx context.Context, key string, _ int64) (io.ReaderAt, io.Closer, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	target, err := s.resolvePath(key)
	if err != nil {
		return nil, nil, err
	}

	f, err := os.Open(target)
	if err != nil {
		return nil, nil, fmt.Errorf("open blob %q: %w", key, err)
	}
	return f, f, nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	target, err := s.resolvePath(key)
	if err != nil {
		return err
	}

	err = os.Remove(target)
	if err != nil {
		return fmt.Errorf("delete blob %q: %w", key, err)
	}
	return nil
}

func (s *Store) resolvePath(key string) (string, error) {
	if key == "." || strings.Contains(key, `\`) || filepath.VolumeName(key) != "" || !fs.ValidPath(key) {
		return "", fmt.Errorf("invalid storage key %q", key)
	}
	return filepath.Join(s.baseDir, filepath.FromSlash(key)), nil
}
