package imagemeta

import (
	"errors"
	"io"
	"niverwizard/internal/domain/attachment"

	im "github.com/evanoberholster/imagemeta"
	"github.com/evanoberholster/imagemeta/meta/exif"
)

type Extractor struct{}

func NewExtractor() *Extractor {
	return &Extractor{}
}

func (e *Extractor) Extract(r io.ReadSeeker) (*attachment.Exif, error) {
	ex, err := im.Decode(r)
	if err != nil {
		if isMissingMetadata(err) {
			return nil, attachment.ErrNoExifMetadata
		}
		return nil, err
	}

	return toAttachmentExif(ex), nil
}

func toAttachmentExif(ex exif.Exif) *attachment.Exif {
	iso := int(ex.ExifIFD.ISOSpeedRatings)
	if ex.MakerNote.Nikon != nil && ex.MakerNote.Nikon.ISO > 0 {
		iso = int(ex.MakerNote.Nikon.ISO)
	}

	return &attachment.Exif{
		CameraMake:   ex.IFD0.Make,
		CameraModel:  ex.IFD0.Model,
		LensModel:    ex.ExifIFD.LensModel,
		FocalLength:  float64(ex.ExifIFD.FocalLength),
		Aperture:     float64(ex.ExifIFD.ApertureValue),
		ShutterSpeed: ex.ExifIFD.ShutterSpeedValue.String(),
		ISO:          iso,
		TakenAt:      ex.ExifIFD.DateTimeOriginal,
	}
}

func isMissingMetadata(err error) bool {
	return errors.Is(err, im.ErrNoExif) ||
		errors.Is(err, im.ErrImageTypeNotFound) ||
		errors.Is(err, im.ErrMetadataNotSupported)
}
