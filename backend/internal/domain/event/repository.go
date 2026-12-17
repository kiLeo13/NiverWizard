package event

import (
	"context"
	"time"
)

type Repository interface {
	Create(ctx context.Context, event *Event) (*Event, error)
	HasEventsWithinWindow(ctx context.Context, ownerID int64, startsAt time.Time, window time.Duration) (bool, error)
	HasEventWithSlug(ctx context.Context, ownerID int64, slug string) (bool, error)
}
