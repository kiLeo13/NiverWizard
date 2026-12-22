package httpatt

import (
	"niverwizard/internal/domain/attachment"
	"strconv"
	"time"
)

type AttachmentResponse struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	AuthorID   string `json:"author_id"`
	URL        string `json:"url"`
	SizeBytes  int64  `json:"size_bytes"`
	ExifStatus string `json:"exif_status"`
	UploadedAt string `json:"uploaded_at"`
}

func FromAttachmentDomain(a *attachment.Attachment, baseURL string) *AttachmentResponse {
	if a == nil {
		return nil
	}

	return &AttachmentResponse{
		ID:         strconv.FormatInt(a.ID, 10),
		Name:       a.Name,
		AuthorID:   strconv.FormatInt(a.UploadedBy, 10),
		URL:        baseURL + a.StorageKey,
		SizeBytes:  a.SizeBytes,
		ExifStatus: string(a.ExifStatus),
		UploadedAt: a.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
