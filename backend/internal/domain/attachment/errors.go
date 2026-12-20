package attachment

import "errors"

var (
	ErrNotFound          = errors.New("attachment not found")
	ErrInvalidAttachment = errors.New("invalid attachment")
	ErrAlreadyReady      = errors.New("attachment is already confirmed")
	ErrObjectNotUploaded = errors.New("object not found in storage")
	ErrNoExifMetadata    = errors.New("no exif metadata found")
	ErrSizeExceeded      = errors.New("uploaded object exceeds allowed size")
	ErrMetadataBudget    = errors.New("metadata extraction byte budget exceeded")
)
