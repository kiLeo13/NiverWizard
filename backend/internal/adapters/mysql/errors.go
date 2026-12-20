package mysql

import "errors"

var (
	errNilUserProvided       = errors.New("user cannot be nil")
	errNilEventProvided      = errors.New("event cannot be nil")
	errNilSessionProvided    = errors.New("auth cannot be nil")
	errNilAttachmentProvided = errors.New("attachment cannot be nil")
)
