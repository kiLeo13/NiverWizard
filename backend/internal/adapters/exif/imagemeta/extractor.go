package imagemeta

import (
	"errors"
	"io"
	"niverwizard/internal/domain/attachment"

	im "github.com/evanoberholster/imagemeta"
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

	out := &attachment.Exif{
		CameraMake:  ex.IFD0.Make,
		CameraModel: ex.IFD0.Model,
		TakenAt:     ex.ExifIFD.DateTimeOriginal,
	}
	return out, nil
}

func isMissingMetadata(err error) bool {
	return errors.Is(err, im.ErrNoExif) ||
		errors.Is(err, im.ErrImageTypeNotFound) ||
		errors.Is(err, im.ErrMetadataNotSupported)
}
