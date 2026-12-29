package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"niverwizard/internal/config"
	"niverwizard/internal/domain/attachment"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

const (
	defaultRangeChunkBytes int64 = 64 * 1024
	defaultRangeMaxBytes   int64 = 512 * 1024
)

type Store struct {
	client *awss3.Client
	bucket string
}

func New(ctx context.Context, cfg config.BlobStoreConfig) (*Store, error) {
	if cfg.S3Bucket == "" {
		return nil, errors.New("s3 bucket is empty")
	}
	if cfg.S3Region == "" {
		return nil, errors.New("s3 region is empty")
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.S3Region))
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	return &Store{
		client: awss3.NewFromConfig(awsCfg),
		bucket: cfg.S3Bucket,
	}, nil
}

func (s *Store) Put(ctx context.Context, key string, r io.Reader, sizeBytes int64, contentType string) (*attachment.PutResult, error) {
	if sizeBytes <= 0 {
		return nil, fmt.Errorf("s3 put %q: %w", key, attachment.ErrInvalidAttachment)
	}

	cr := &countingReader{r: r}
	input := &awss3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          cr,
		ContentLength: aws.Int64(sizeBytes),
	}
	if contentType != "" {
		input.ContentType = aws.String(contentType)
	}

	out, err := s.client.PutObject(
		ctx,
		input,
		awss3.WithAPIOptions(v4.SwapComputePayloadSHA256ForUnsignedPayloadMiddleware),
		func(o *awss3.Options) {
			o.RetryMaxAttempts = 1
		},
	)
	if err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) || cr.shortRead || (cr.sawEOF && cr.n < sizeBytes) {
			return nil, fmt.Errorf("s3 put %q: %w", key, attachment.ErrContentLengthTooLarge)
		}
		return nil, fmt.Errorf("s3 put %q: %w", key, err)
	}

	if out == nil {
		s.cleanupObject(ctx, key)
		return nil, fmt.Errorf("s3 put %q: %w", key, attachment.ErrUploadIncomplete)
	}
	if cr.n < sizeBytes {
		s.cleanupObject(ctx, key)
		return nil, fmt.Errorf("s3 put %q: %w", key, attachment.ErrContentLengthTooLarge)
	}
	if cr.n > sizeBytes {
		s.cleanupObject(ctx, key)
		return nil, fmt.Errorf("s3 put %q: %w", key, attachment.ErrContentLengthTooSmall)
	}

	etag := strings.Trim(aws.ToString(out.ETag), `"`)
	if etag == "" {
		s.cleanupObject(ctx, key)
		return nil, fmt.Errorf("s3 put %q: %w", key, attachment.ErrUploadIncomplete)
	}

	return &attachment.PutResult{
		SizeBytes: cr.n,
		ETag:      etag,
	}, nil
}

func (s *Store) cleanupObject(ctx context.Context, key string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = s.Delete(cleanupCtx, key)
}

func (s *Store) OpenReaderAt(ctx context.Context, key string, sizeBytes int64) (io.ReaderAt, io.Closer, error) {
	if sizeBytes <= 0 {
		return nil, nil, fmt.Errorf("invalid object size %d for %q", sizeBytes, key)
	}

	rr := &rangeReaderAt{
		ctx:       ctx,
		client:    s.client,
		bucket:    s.bucket,
		key:       key,
		size:      sizeBytes,
		chunkSize: defaultRangeChunkBytes,
		maxBytes:  defaultRangeMaxBytes,
		winStart:  -1,
	}
	return rr, rr, nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &awss3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var noSuchKey *types.NoSuchKey
		var notFound *types.NotFound
		if errors.As(err, &noSuchKey) || errors.As(err, &notFound) {
			return nil
		}
		return fmt.Errorf("s3 delete %q: %w", key, err)
	}
	return nil
}

type countingReader struct {
	r         io.Reader
	n         int64
	sawEOF    bool
	shortRead bool
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	if errors.Is(err, io.EOF) {
		c.sawEOF = true
	} else if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, os.ErrDeadlineExceeded) {
		c.shortRead = true
	} else if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			c.shortRead = true
		}
	}
	return n, err
}
