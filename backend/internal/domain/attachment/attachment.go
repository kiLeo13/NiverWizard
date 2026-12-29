package attachment

import "time"

type ExifStatus string

const (
	StatusUnavailable ExifStatus = "unavailable"
	StatusPending     ExifStatus = "pending"
	StatusDone        ExifStatus = "done"
	StatusFailed      ExifStatus = "failed"

	maxFilenameLength = 255
)

type Attachment struct {
	ID          int64
	UploadedBy  int64
	Name        string
	StorageKey  string
	ContentType string
	SizeBytes   int64
	ExifStatus  ExifStatus
	Exif        *Exif
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
