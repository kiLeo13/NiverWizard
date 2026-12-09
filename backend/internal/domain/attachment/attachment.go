package attachment

import "time"

type Attachment struct {
	ID int64

	Name        string
	StorageKey  string
	ContentType string
	SizeBytes   int64

	CreatedAt time.Time
}
