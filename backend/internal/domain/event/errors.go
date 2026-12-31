package event

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrMemberNotFound     = errors.New("member not found")
	ErrEventIsDraft       = errors.New("event is draft")
	ErrSelfAdd            = errors.New("cannot add itself to event")
	ErrSlugRequiresDraft  = errors.New("event slug can only change while draft")
	ErrCannotRedraft      = errors.New("published event cannot become a draft")
	ErrSlugUsed           = errors.New("event slug is already used")
	ErrEmptyUpdate        = errors.New("no fields to update")
	ErrInvalidUpdate      = errors.New("invalid event update")
	ErrMemberUpdateMember = errors.New("member update hierarchy member")
)
