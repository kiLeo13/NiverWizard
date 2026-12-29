package attachment

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"os"

	"github.com/gabriel-vasile/mimetype"
)

// sniffBufferBytes matches mimetype's default inspection window so magic-byte
// detection runs against the leading bytes before writing to the blobstore.
const sniffBufferBytes = 4096

// isShortBodyError reports whether a read error on the incoming upload stream
// means the sender failed to deliver the declared Content-Length: either closing
// early (io.ErrUnexpectedEOF) or stalling until ReadTimeout fires.
func isShortBodyError(err error) bool {
	if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

// normalizeContentType parses a raw Content-Type header and returns its
// normalized media type (lowercase "type/subtype" without parameters).
// Returns ErrInvalidAttachment if the header is malformed or empty.
func normalizeContentType(raw string) (string, error) {
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil || mediaType == "" {
		return "", ErrInvalidAttachment
	}
	return mediaType, nil
}

// inspectUpload reads up to sniffBufferBytes (bounded by sizeBytes) from r
// before any blobstore write occurs. It verifies that the stream does not end
// early relative to sizeBytes and that the detected MIME type matches
// declaredType, then returns a reader that replays the buffered prefix followed
// by the rest of r while enforcing an exact byte count of sizeBytes.
func inspectUpload(r io.Reader, sizeBytes int64, declaredType string) (io.Reader, error) {
	prefixLen := min(sizeBytes, int64(sniffBufferBytes))
	prefix := make([]byte, prefixLen)

	n, err := io.ReadFull(r, prefix)
	if err != nil {
		if isShortBodyError(err) || errors.Is(err, io.EOF) {
			return nil, ErrContentLengthTooLarge
		}
		return nil, fmt.Errorf("read upload prefix: %w", err)
	}
	prefix = prefix[:n]

	detected := mimetype.Detect(prefix)
	if !detected.Is(declaredType) {
		return nil, ErrContentTypeMismatch
	}

	combined := io.MultiReader(bytes.NewReader(prefix), r)
	return &exactSizeReader{r: combined, expected: sizeBytes}, nil
}

// exactSizeReader wraps an io.Reader and enforces that it yields exactly
// expected bytes. Ending early or timing out becomes sticky
// ErrContentLengthTooLarge; yielding extra bytes becomes sticky
// ErrContentLengthTooSmall.
type exactSizeReader struct {
	r        io.Reader
	expected int64
	read     int64
	done     bool
	err      error
}

// Read forwards reads from the underlying reader while enforcing expected byte
// count semantics. Once expected bytes have been returned, it probes one extra
// byte to catch readers carrying trailing data beyond Content-Length.
func (e *exactSizeReader) Read(p []byte) (int, error) {
	if e.err != nil {
		return 0, e.err
	}
	if e.done {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}

	remaining := e.expected - e.read
	if remaining == 0 {
		return 0, e.probeEOF()
	}

	// Cap the read at remaining+1 so we can detect an extra byte without
	// consuming more than necessary from the underlying stream.
	if int64(len(p))-1 > remaining {
		p = p[:remaining+1]
	}

	n, err := e.r.Read(p)
	if int64(n) > remaining {
		e.read = e.expected
		e.err = ErrContentLengthTooSmall
		return int(remaining), e.err
	}

	e.read += int64(n)
	if err != nil {
		return n, e.handleReadErr(err)
	}
	return n, nil
}

// probeEOF reads a single byte after expected bytes have been delivered to
// confirm the stream actually ends at expected.
func (e *exactSizeReader) probeEOF() error {
	var probe [1]byte
	n, err := e.r.Read(probe[:])
	if n > 0 {
		e.err = ErrContentLengthTooSmall
		return e.err
	}
	if errors.Is(err, io.EOF) {
		e.done = true
		return io.EOF
	}
	if isShortBodyError(err) {
		e.err = ErrContentLengthTooLarge
		return e.err
	}
	return err
}

// handleReadErr translates EOF, unexpected EOF, and read timeouts into the
// appropriate sticky domain error based on how many bytes have been read.
func (e *exactSizeReader) handleReadErr(err error) error {
	if isShortBodyError(err) {
		e.err = ErrContentLengthTooLarge
		return e.err
	}
	if errors.Is(err, io.EOF) {
		if e.read < e.expected {
			e.err = ErrContentLengthTooLarge
			return e.err
		}
		e.done = true
		return io.EOF
	}
	e.err = err
	return err
}
