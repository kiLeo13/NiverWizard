package attachment

import (
	"context"
	"io"
)

type PutResult struct {
	SizeBytes int64
	ETag      string
}

type Blobstore interface {
	Put(ctx context.Context, key string, r io.Reader, sizeBytes int64, contentType string) (*PutResult, error)
	OpenReaderAt(ctx context.Context, key string, sizeBytes int64) (io.ReaderAt, io.Closer, error)
	Delete(ctx context.Context, key string) error
}
