package mysql

import (
	"niverwizard/internal/domain/attachment"
	"time"
)

type AttachmentModel struct {
	ID           int64   `gorm:"column:id;primary_key"`
	UploadedBy   int64   `gorm:"column:uploaded_by"`
	Name         string  `gorm:"column:name"`
	StorageKey   string  `gorm:"column:storage_key"`
	ContentType  string  `gorm:"column:content_type"`
	SizeBytes    int64   `gorm:"column:size_bytes"`
	ExifStatus   string  `gorm:"column:exif_status"`
	CameraMake   string  `gorm:"column:camera_make"`
	CameraModel  string  `gorm:"column:camera_model"`
	LensModel    string  `gorm:"column:lens_model"`
	FocalLength  float64 `gorm:"column:focal_length"`
	Aperture     float64 `gorm:"column:aperture"`
	ShutterSpeed string  `gorm:"column:shutter_speed"`
	ISO          int     `gorm:"column:iso"`
	TakenAt      int64   `gorm:"column:taken_at"`
	CreatedAt    int64   `gorm:"column:created_at"`
}

func (*AttachmentModel) TableName() string {
	return "attachments"
}

func (a *AttachmentModel) toDomain() *attachment.Attachment {
	return &attachment.Attachment{
		ID:          a.ID,
		UploadedBy:  a.UploadedBy,
		Name:        a.Name,
		StorageKey:  a.StorageKey,
		ContentType: a.ContentType,
		SizeBytes:   a.SizeBytes,
		ExifStatus:  attachment.ExifStatus(a.ExifStatus),
		Exif: &attachment.Exif{
			CameraMake:   a.CameraMake,
			CameraModel:  a.CameraModel,
			LensModel:    a.LensModel,
			FocalLength:  a.FocalLength,
			Aperture:     a.Aperture,
			ShutterSpeed: a.ShutterSpeed,
			ISO:          a.ISO,
			TakenAt:      unixToZeroableTime(a.TakenAt),
		},
		CreatedAt: *toTime(&a.CreatedAt),
	}
}

func fromAttachmentDomain(a *attachment.Attachment) *AttachmentModel {
	exif := &attachment.Exif{}
	if a.Exif != nil {
		exif = a.Exif
	}

	return &AttachmentModel{
		ID:           a.ID,
		UploadedBy:   a.UploadedBy,
		Name:         a.Name,
		StorageKey:   a.StorageKey,
		ContentType:  a.ContentType,
		SizeBytes:    a.SizeBytes,
		ExifStatus:   string(a.ExifStatus),
		CameraMake:   exif.CameraMake,
		CameraModel:  exif.CameraModel,
		LensModel:    exif.LensModel,
		FocalLength:  exif.FocalLength,
		Aperture:     exif.Aperture,
		ShutterSpeed: exif.ShutterSpeed,
		ISO:          exif.ISO,
		TakenAt:      toUnix(exif.TakenAt),
		CreatedAt:    toUnix(a.CreatedAt),
	}
}

// unixToZeroableTime maps stored 0 to Go's zero time.Time instead of 1970-01-01.
func unixToZeroableTime(ts int64) time.Time {
	if ts <= 0 {
		return time.Time{}
	}
	return time.Unix(ts, 0).UTC()
}
