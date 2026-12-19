package event

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrEventIsDraft      = errors.New("event is draft")
	ErrSlugRequiresDraft = errors.New("event slug can only change while draft")
	ErrCannotRedraft     = errors.New("published event cannot become a draft")
	ErrStartsAtTooSoon   = errors.New("event starts in less than one hour")
	ErrSlugUsed          = errors.New("event slug is already used")
	ErrEmptyUpdate       = errors.New("no event fields to update")
	ErrInvalidUpdate     = errors.New("invalid event update")
)
