package appevent

import (
	"errors"
	domainevent "niverwizard/internal/domain/event"
)

var (
	ErrEventsTooClose       = errors.New("events too close")
	ErrSlugUsed             = domainevent.ErrSlugUsed
	ErrEmptyUpdate          = domainevent.ErrEmptyUpdate
	ErrStorageLimitExceeded = errors.New("event storage limit exceeded")
)
