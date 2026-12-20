package local

import "errors"

var (
	ErrEmptyLocalPath = errors.New("local blobstore path is empty")
)
