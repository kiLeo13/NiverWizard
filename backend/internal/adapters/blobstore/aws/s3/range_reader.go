package s3

import (
	"context"
	"fmt"
	"io"
	"niverwizard/internal/domain/attachment"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

type rangeReaderAt struct {
	ctx       context.Context
	client    *awss3.Client
	bucket    string
	key       string
	size      int64
	chunkSize int64
	maxBytes  int64
	fetched   int64

	winStart int64
	winData  []byte
}

func (r *rangeReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if off < 0 {
		return 0, fmt.Errorf("negative offset %d", off)
	}
	if off >= r.size {
		return 0, io.EOF
	}

	reqEnd := off + int64(len(p))
	eof := false
	if reqEnd > r.size {
		reqEnd = r.size
		eof = true
	}

	need := int(reqEnd - off)
	if off < r.winStart || reqEnd > r.winStart+int64(len(r.winData)) {
		remaining := r.maxBytes - r.fetched
		if int64(need) > remaining {
			return 0, attachment.ErrMetadataBudget
		}

		fetchLen := r.chunkSize
		if int64(need) > fetchLen {
			fetchLen = int64(need)
		}
		if fetchLen > remaining {
			fetchLen = remaining
		}
		if off+fetchLen > r.size {
			fetchLen = r.size - off
		}

		out, err := r.client.GetObject(r.ctx, &awss3.GetObjectInput{
			Bucket: aws.String(r.bucket),
			Key:    aws.String(r.key),
			Range:  aws.String(fmt.Sprintf("bytes=%d-%d", off, off+fetchLen-1)),
		})
		if err != nil {
			return 0, fmt.Errorf("s3 range get %q [%d-%d]: %w", r.key, off, off+fetchLen-1, err)
		}
		defer out.Body.Close()

		buf, err := io.ReadAll(io.LimitReader(out.Body, fetchLen))
		if err != nil {
			return 0, fmt.Errorf("read s3 range %q: %w", r.key, err)
		}
		if len(buf) == 0 {
			return 0, io.EOF
		}

		r.winStart = off
		r.winData = buf
		r.fetched += int64(len(buf))
	}

	rel := int(off - r.winStart)
	if rel >= len(r.winData) {
		return 0, io.EOF
	}

	n := copy(p, r.winData[rel:])
	if eof || n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (r *rangeReaderAt) Close() error { return nil }
