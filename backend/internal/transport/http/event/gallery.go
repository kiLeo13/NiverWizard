package httpevent

import (
	"niverwizard/internal/domain/attachment"
	httpatt "niverwizard/internal/transport/http/attachment"
	"time"
)

type GalleryAttachmentResponse struct {
	*httpatt.AttachmentResponse
	Exif *ExifResponse `json:"exif"`
}

func fromGalleryAttachmentDomain(a *attachment.Attachment, baseURL string) *GalleryAttachmentResponse {
	if a == nil {
		return nil
	}

	exif := fromExifDomain(a.Exif)
	if a.ExifStatus != attachment.StatusDone {
		exif = nil
	}

	return &GalleryAttachmentResponse{
		AttachmentResponse: httpatt.FromAttachmentDomain(a, baseURL),
		Exif:               exif,
	}
}

type ExifResponse struct {
	CameraMake   string  `json:"camera_make"`
	CameraModel  string  `json:"camera_model"`
	LensModel    string  `json:"lens_model"`
	FocalLength  float64 `json:"focal_length"`
	Aperture     float64 `json:"aperture"`
	ShutterSpeed string  `json:"shutter_speed"`
	ISO          int     `json:"iso"`
	TakenAt      string  `json:"taken_at"`
}

func fromExifDomain(e *attachment.Exif) *ExifResponse {
	if e == nil {
		return nil
	}
	return &ExifResponse{
		CameraMake:   e.CameraMake,
		CameraModel:  e.CameraModel,
		LensModel:    e.LensModel,
		FocalLength:  e.FocalLength,
		Aperture:     e.Aperture,
		ShutterSpeed: e.ShutterSpeed,
		ISO:          e.ISO,
		TakenAt:      e.TakenAt.UTC().Format(time.RFC3339),
	}
}
