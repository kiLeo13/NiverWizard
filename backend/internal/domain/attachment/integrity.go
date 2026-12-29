package attachment

import (
	"encoding/binary"
	"fmt"
	"io"
)

// mediaValidator performs streaming, O(1)-memory container/framing validation
// to detect truncated uploads without decompressing media payloads.
type mediaValidator interface {
	// Write inspects the next chunk of bytes from the upload stream.
	// It may return ErrTruncatedPayload early if framing is definitively invalid.
	Write(p []byte) error
	// Finish asserts that the stream reached a valid container/file terminator
	// once EOF has been observed.
	Finish() error
}

// newMediaValidator returns a streaming structural validator for media types
// whose framing can be checked in O(1) memory, or nil if no validator exists.
func newMediaValidator(mediaType string) mediaValidator {
	switch mediaType {
	case "image/jpeg":
		return &jpegValidator{}
	case "image/png":
		return &pngValidator{}
	case "image/gif":
		return &gifValidator{}
	case "image/webp":
		return &webpValidator{}
	case "video/mp4", "video/quicktime", "image/heic", "image/heif", "image/avif":
		return &bmffValidator{}
	default:
		return nil
	}
}

// validatingReader feeds bytes pulled from r into v during passthrough streaming.
type validatingReader struct {
	r io.Reader
	v mediaValidator
}

// Read delegates to the underlying reader and forwards any bytes read into the
// mediaValidator. If both the underlying read and validation fail, the
// underlying non-EOF error (e.g., timeout or short read) is preserved.
func (vr *validatingReader) Read(p []byte) (int, error) {
	n, err := vr.r.Read(p)
	if n > 0 {
		if verr := vr.v.Write(p[:n]); verr != nil {
			if err != nil && err != io.EOF {
				return n, err
			}
			return n, verr
		}
	}
	return n, err
}

// skipBytes advances index i within p by up to remaining bytes. It returns the
// updated index, updated remaining count, and whether the full skip completed.
func skipBytes(p []byte, i int, remaining int64) (next int, left int64, done bool) {
	avail := int64(len(p) - i)
	if avail < remaining {
		return len(p), remaining - avail, false
	}
	return i + int(remaining), 0, true
}

const (
	jpegMarkerPrefix = 0xFF
	jpegMarkerTEM    = 0x01 // Temporary private marker (standalone).
	jpegMarkerRST0   = 0xD0 // Restart markers RST0–RST7 (standalone).
	jpegMarkerRST7   = 0xD7
	jpegMarkerSOI    = 0xD8 // Start of Image.
	jpegMarkerEOI    = 0xD9 // End of Image.
	jpegMarkerSOS    = 0xDA // Start of Scan (entropy-coded data follows).
)

// jpegValidator walks JPEG marker segments and entropy-coded scans in O(1)
// memory. Segment payloads are skipped so embedded EXIF thumbnails cannot
// trigger EOI early, and the stream must reach a top-level EOI after an SOS.
type jpegValidator struct {
	state    jpegState
	hdrPos   int
	hdrBuf   [2]byte
	skipLeft int64
	marker   byte
	inScan   bool
	sawSOS   bool
	complete bool
}

type jpegState int

const (
	jpegStateSOI jpegState = iota
	jpegStateFindFF
	jpegStateMarker
	jpegStateLength
	jpegStateSkip
	jpegStateDone
)

// Write consumes the next chunk of a JPEG stream, advancing the marker/scan
// state machine until a top-level EOI marker is seen.
func (j *jpegValidator) Write(p []byte) error {
	for i := 0; i < len(p); {
		switch j.state {
		case jpegStateDone:
			return nil

		case jpegStateSOI:
			j.hdrBuf[j.hdrPos] = p[i]
			j.hdrPos++
			i++
			if j.hdrPos == 2 {
				if j.hdrBuf[0] != jpegMarkerPrefix || j.hdrBuf[1] != jpegMarkerSOI {
					return ErrTruncatedPayload
				}
				j.hdrPos = 0
				j.state = jpegStateFindFF
			}

		case jpegStateFindFF:
			for i < len(p) && p[i] != jpegMarkerPrefix {
				i++
			}
			if i < len(p) {
				i++ // consume 0xFF
				j.state = jpegStateMarker
			}

		case jpegStateMarker:
			b := p[i]
			i++
			if err := j.handleMarker(b); err != nil {
				return err
			}

		case jpegStateLength:
			j.hdrBuf[j.hdrPos] = p[i]
			j.hdrPos++
			i++
			if j.hdrPos == 2 {
				if err := j.handleSegmentLength(); err != nil {
					return err
				}
			}

		case jpegStateSkip:
			var done bool
			i, j.skipLeft, done = skipBytes(p, i, j.skipLeft)
			if done {
				j.state = jpegStateFindFF
			}
		}
	}
	return nil
}

// handleMarker processes the byte immediately following a 0xFF marker prefix.
func (j *jpegValidator) handleMarker(b byte) error {
	switch {
	case b == jpegMarkerPrefix:
		// Repeated 0xFF fill bytes are allowed before any marker.
		return nil
	case b == 0x00:
		// 0xFF 0x00 is byte-stuffed literal data inside an entropy-coded scan.
		if j.inScan {
			j.state = jpegStateFindFF
			return nil
		}
		return ErrTruncatedPayload
	case b == jpegMarkerEOI:
		j.inScan = false
		j.complete = true
		j.state = jpegStateDone
		return nil
	case b == jpegMarkerTEM || (b >= jpegMarkerRST0 && b <= jpegMarkerRST7):
		// Standalone markers carry no length field.
		j.state = jpegStateFindFF
		return nil
	default:
		j.inScan = false
		j.marker = b
		j.hdrPos = 0
		j.state = jpegStateLength
		return nil
	}
}

// handleSegmentLength parses the 2-byte big-endian segment length (which
// includes itself) and schedules skipping the remaining segment payload.
func (j *jpegValidator) handleSegmentLength() error {
	segLen := int(binary.BigEndian.Uint16(j.hdrBuf[:]))
	if segLen < 2 {
		return ErrTruncatedPayload
	}
	j.skipLeft = int64(segLen - 2)
	if j.marker == jpegMarkerSOS {
		j.sawSOS = true
		j.inScan = true
	}
	if j.skipLeft == 0 {
		j.state = jpegStateFindFF
	} else {
		j.state = jpegStateSkip
	}
	return nil
}

// Finish verifies that at least one SOS scan was seen and a top-level EOI was reached.
func (j *jpegValidator) Finish() error {
	if !j.complete || !j.sawSOS {
		return fmt.Errorf("%w: incomplete jpeg stream", ErrTruncatedPayload)
	}
	return nil
}

const (
	pngIHDRLength = 13
	pngCRCLength  = 4
)

var pngSignature = [8]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}

// pngValidator walks PNG chunks in O(1) memory, verifying the 8-byte signature,
// that the first chunk is a 13-byte IHDR, and that the stream reaches a
// zero-length IEND chunk including its trailing 4-byte CRC.
type pngValidator struct {
	state    pngState
	buf      [8]byte
	pos      int
	skipLeft int64
	chunkTyp [4]byte
	chunkLen uint32
	sawIHDR  bool
	complete bool
}

type pngState int

const (
	pngStateSig pngState = iota
	pngStateChunkHdr
	pngStateChunkData
	pngStateChunkCRC
	pngStateDone
)

// Write consumes the next chunk of a PNG stream, skipping chunk payloads and
// CRCs while checking chunk boundaries until IEND completes.
func (v *pngValidator) Write(p []byte) error {
	for i := 0; i < len(p); {
		switch v.state {
		case pngStateDone:
			return nil

		case pngStateSig:
			v.buf[v.pos] = p[i]
			v.pos++
			i++
			if v.pos == 8 {
				if v.buf != pngSignature {
					return ErrTruncatedPayload
				}
				v.pos = 0
				v.state = pngStateChunkHdr
			}

		case pngStateChunkHdr:
			v.buf[v.pos] = p[i]
			v.pos++
			i++
			if v.pos == 8 {
				if err := v.handleChunkHeader(); err != nil {
					return err
				}
			}

		case pngStateChunkData:
			var done bool
			i, v.skipLeft, done = skipBytes(p, i, v.skipLeft)
			if done {
				v.skipLeft = pngCRCLength
				v.state = pngStateChunkCRC
			}

		case pngStateChunkCRC:
			var done bool
			i, v.skipLeft, done = skipBytes(p, i, v.skipLeft)
			if done {
				if string(v.chunkTyp[:]) == "IEND" {
					v.complete = true
					v.state = pngStateDone
				} else {
					v.state = pngStateChunkHdr
				}
			}
		}
	}
	return nil
}

// handleChunkHeader parses the 4-byte length and 4-byte type of a PNG chunk,
// enforcing IHDR-first and zero-length IEND rules.
func (v *pngValidator) handleChunkHeader() error {
	v.chunkLen = binary.BigEndian.Uint32(v.buf[:4])
	copy(v.chunkTyp[:], v.buf[4:8])
	v.pos = 0

	typ := string(v.chunkTyp[:])
	if !v.sawIHDR {
		if typ != "IHDR" || v.chunkLen != pngIHDRLength {
			return ErrTruncatedPayload
		}
		v.sawIHDR = true
	}
	if typ == "IEND" && v.chunkLen != 0 {
		return ErrTruncatedPayload
	}

	if v.chunkLen == 0 {
		v.skipLeft = pngCRCLength
		v.state = pngStateChunkCRC
	} else {
		v.skipLeft = int64(v.chunkLen)
		v.state = pngStateChunkData
	}
	return nil
}

// Finish verifies that IHDR and a complete IEND chunk (with CRC) were seen.
func (v *pngValidator) Finish() error {
	if !v.sawIHDR || !v.complete {
		return fmt.Errorf("%w: incomplete png stream", ErrTruncatedPayload)
	}
	return nil
}

const (
	gifExtIntroducer  = 0x21 // Extension block introducer ('!').
	gifImageSeparator = 0x2C // Image descriptor introducer (',').
	gifTrailer        = 0x3B // End-of-stream trailer (';').
)

// gifValidator walks GIF headers, color tables, extensions, and image data
// sub-blocks in O(1) memory, confirming the stream ends with trailer byte 0x3B.
type gifValidator struct {
	state    gifState
	buf      [13]byte
	pos      int
	skipLeft int64
	next     gifState
	complete bool
}

type gifState int

const (
	gifStateHeader gifState = iota
	gifStateBlockIntro
	gifStateExtLabel
	gifStateImageDesc
	gifStateLZWMin
	gifStateSubBlockLen
	gifStateSkip
	gifStateDone
)

// Write consumes the next chunk of a GIF stream until the trailer byte is seen.
func (g *gifValidator) Write(p []byte) error {
	for i := 0; i < len(p); {
		switch g.state {
		case gifStateDone:
			return nil

		case gifStateHeader:
			g.buf[g.pos] = p[i]
			g.pos++
			i++
			if g.pos == 13 {
				if err := g.handleHeader(); err != nil {
					return err
				}
			}

		case gifStateBlockIntro:
			b := p[i]
			i++
			switch b {
			case gifTrailer:
				g.complete = true
				g.state = gifStateDone
			case gifExtIntroducer:
				g.state = gifStateExtLabel
			case gifImageSeparator:
				g.pos = 0
				g.state = gifStateImageDesc
			default:
				return ErrTruncatedPayload
			}

		case gifStateExtLabel:
			i++ // consume extension label
			g.state = gifStateSubBlockLen

		case gifStateImageDesc:
			g.buf[g.pos] = p[i]
			g.pos++
			i++
			if g.pos == 9 {
				g.skipColorTable(g.buf[8], gifStateLZWMin)
			}

		case gifStateLZWMin:
			i++ // consume LZW minimum code size
			g.state = gifStateSubBlockLen

		case gifStateSubBlockLen:
			n := p[i]
			i++
			if n == 0 {
				g.state = gifStateBlockIntro
			} else {
				g.skipLeft = int64(n)
				g.next = gifStateSubBlockLen
				g.state = gifStateSkip
			}

		case gifStateSkip:
			var done bool
			i, g.skipLeft, done = skipBytes(p, i, g.skipLeft)
			if done {
				g.state = g.next
			}
		}
	}
	return nil
}

// handleHeader validates the GIF87a/GIF89a signature and schedules skipping
// the optional global color table declared in the logical screen descriptor.
func (g *gifValidator) handleHeader() error {
	hdr := string(g.buf[:6])
	if hdr != "GIF87a" && hdr != "GIF89a" {
		return ErrTruncatedPayload
	}
	g.skipColorTable(g.buf[10], gifStateBlockIntro)
	return nil
}

// skipColorTable checks the packed flag byte's high bit and either skips the
// 3 * 2^(N+1)-byte color table or transitions directly to next.
func (g *gifValidator) skipColorTable(packed byte, next gifState) {
	g.pos = 0
	if packed&0x80 != 0 {
		g.skipLeft = int64(3 * (1 << ((packed & 0x07) + 1)))
		g.next = next
		g.state = gifStateSkip
		return
	}
	g.state = next
}

// Finish verifies that the GIF trailer byte (0x3B) was reached.
func (g *gifValidator) Finish() error {
	if !g.complete {
		return fmt.Errorf("%w: incomplete gif stream", ErrTruncatedPayload)
	}
	return nil
}

const webpHeaderLen = 12

// webpValidator parses the 12-byte RIFF/WEBP header and ensures the total byte
// count received is at least the container length declared in the header.
type webpValidator struct {
	hdr      [webpHeaderLen]byte
	hdrPos   int
	expected int64
	seen     int64
}

// Write records bytes seen and validates the RIFF/WEBP signature once 12 bytes
// have been collected.
func (w *webpValidator) Write(p []byte) error {
	w.seen += int64(len(p))
	for i := 0; i < len(p) && w.hdrPos < webpHeaderLen; i++ {
		w.hdr[w.hdrPos] = p[i]
		w.hdrPos++
		if w.hdrPos == webpHeaderLen {
			if string(w.hdr[:4]) != "RIFF" || string(w.hdr[8:12]) != "WEBP" {
				return ErrTruncatedPayload
			}
			// RIFF chunk size excludes the 8-byte "RIFF" + uint32 size prefix.
			w.expected = int64(binary.LittleEndian.Uint32(w.hdr[4:8])) + 8
		}
	}
	return nil
}

// Finish verifies the full declared RIFF container length was received.
func (w *webpValidator) Finish() error {
	if w.hdrPos < webpHeaderLen || w.seen < w.expected {
		return fmt.Errorf("%w: incomplete webp container", ErrTruncatedPayload)
	}
	return nil
}

// bmffValidator walks top-level ISO BMFF boxes (MP4, MOV, HEIC, HEIF, AVIF) in
// O(1) memory and confirms every box finishes cleanly at the end of the stream.
type bmffValidator struct {
	state    bmffState
	buf      [8]byte
	pos      int
	skipLeft int64
	sawBox   bool
	toEOF    bool
}

type bmffState int

const (
	bmffStateHeader bmffState = iota
	bmffStateExtSize
	bmffStateSkip
	bmffStateToEOF
)

// Write consumes the next chunk of an ISO BMFF stream, stepping across
// top-level box boundaries (including 64-bit extended sizes and to-EOF boxes).
func (b *bmffValidator) Write(p []byte) error {
	for i := 0; i < len(p); {
		switch b.state {
		case bmffStateToEOF:
			return nil

		case bmffStateHeader:
			b.buf[b.pos] = p[i]
			b.pos++
			i++
			if b.pos == 8 {
				if err := b.handleBoxHeader(); err != nil {
					return err
				}
			}

		case bmffStateExtSize:
			b.buf[b.pos] = p[i]
			b.pos++
			i++
			if b.pos == 8 {
				if err := b.handleExtendedSize(); err != nil {
					return err
				}
			}

		case bmffStateSkip:
			var done bool
			i, b.skipLeft, done = skipBytes(p, i, b.skipLeft)
			if done {
				b.state = bmffStateHeader
			}
		}
	}
	return nil
}

// handleBoxHeader decodes the 32-bit big-endian box size. Size 0 means the box
// extends to EOF; size 1 means a 64-bit largesize field follows.
func (b *bmffValidator) handleBoxHeader() error {
	size32 := binary.BigEndian.Uint32(b.buf[:4])
	b.pos = 0
	b.sawBox = true

	switch size32 {
	case 0:
		b.toEOF = true
		b.state = bmffStateToEOF
	case 1:
		b.state = bmffStateExtSize
	default:
		if size32 < 8 {
			return ErrTruncatedPayload
		}
		b.scheduleSkip(int64(size32 - 8))
	}
	return nil
}

// handleExtendedSize decodes the 64-bit box largesize following size32 == 1.
func (b *bmffValidator) handleExtendedSize() error {
	size64 := binary.BigEndian.Uint64(b.buf[:8])
	b.pos = 0
	if size64 < 16 {
		return ErrTruncatedPayload
	}
	b.scheduleSkip(int64(size64 - 16))
	return nil
}

// scheduleSkip transitions to bmffStateSkip if payload bytes remain, or back
// to bmffStateHeader for an empty box.
func (b *bmffValidator) scheduleSkip(payloadBytes int64) {
	b.skipLeft = payloadBytes
	if b.skipLeft == 0 {
		b.state = bmffStateHeader
	} else {
		b.state = bmffStateSkip
	}
}

// Finish verifies at least one box was parsed and the stream ended on a clean
// box boundary (or inside an explicit size-0 to-EOF box).
func (b *bmffValidator) Finish() error {
	if !b.sawBox {
		return fmt.Errorf("%w: empty iso bmff stream", ErrTruncatedPayload)
	}
	if b.toEOF {
		return nil
	}
	if b.state != bmffStateHeader || b.pos != 0 || b.skipLeft != 0 {
		return fmt.Errorf("%w: incomplete iso bmff box", ErrTruncatedPayload)
	}
	return nil
}
