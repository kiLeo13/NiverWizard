package event

import "errors"

var (
	ErrEventsTooClose = errors.New("events too close")
	ErrSlugUsed       = errors.New("slug is already used")
)
