package attachment

import "errors"

var (
	ErrNotFound              = errors.New("attachment not found")
	ErrInvalidAttachment     = errors.New("invalid attachment")
	ErrAlreadyReady          = errors.New("attachment is already confirmed")
	ErrFilenameTooLong       = errors.New("filename too big")
	ErrObjectNotUploaded     = errors.New("object not found in storage")
	ErrNoExifMetadata        = errors.New("no exif metadata found")
	ErrSizeExceeded          = errors.New("uploaded object exceeds allowed size")
	ErrContentLengthTooLarge = errors.New("declared content length exceeds actual body size")
	ErrContentLengthTooSmall = errors.New("actual body size exceeds declared content length")
	ErrContentTypeMismatch   = errors.New("declared content type does not match file content")
	ErrTruncatedPayload      = errors.New("uploaded file is incomplete or truncated")
	ErrUploadIncomplete      = errors.New("attachment upload did not complete")
	ErrMetadataBudget        = errors.New("metadata extraction byte budget exceeded")
)
