package attachment

import (
	"io"
	"time"
)

type Exif struct {
	CameraMake   string
	CameraModel  string
	LensModel    string
	FocalLength  float64
	Aperture     float64
	ShutterSpeed string
	ISO          int
	TakenAt      time.Time
}

type MetadataExtractor interface {
    Extract(r io.ReadSeeker) (*Exif, error)
}
