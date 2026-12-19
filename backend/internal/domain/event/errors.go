package event

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrEventIsDraft = errors.New("event is draft")
)
