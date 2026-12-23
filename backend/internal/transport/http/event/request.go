package httpevent

import (
	"niverwizard/internal/domain/event"
	"niverwizard/internal/transport/http/location"
	"time"
)

type EventCreateRequest struct {
	Slug         string              `json:"slug" validate:"required,eventslug"`
	Name         string              `json:"name" validate:"required,gte=3,lte=64"`
	IsDraft      bool                `json:"is_draft"`
	PlaylistURL  *string             `json:"playlist_url" validate:"omitnil,spotify_playlist"`
	StartsAt     string              `json:"starts_at" validate:"required,iso8601"`
	RSVPDeadline *string             `json:"rsvp_deadline" validate:"omitnil,iso8601"`
	Location     *httplocation.Place `json:"location" validate:"omitnil"`
}

func (e *EventCreateRequest) toDomain(ownerID int64) *event.CreateParams {
	var loc *event.Location
	if e.Location != nil {
		loc = e.Location.ToDomain()
	}

	return &event.CreateParams{
		OwnerID:     ownerID,
		Slug:        e.Slug,
		Name:        e.Name,
		IsDraft:     e.IsDraft,
		PlaylistURL: e.PlaylistURL,
		StartsAt:    toTime(e.StartsAt),

		Location: loc,
	}
}

type eventListRequest struct {
	Namespace string `param:"namespace" validate:"required,username"`
	Limit     int    `query:"limit" validate:"omitempty,gte=1,lte=100"`
	After     int64  `query:"after" validate:"omitempty,gte=0"`
}

type eventGetRequest struct {
	Namespace string `param:"namespace" validate:"required,username"`
	Slug      string `param:"slug" validate:"required,eventslug"`
}

type eventDeleteRequest struct {
	EventID int64 `param:"event_id" validate:"required"`
}

type eventMemberToggleRequest struct {
	EventID  int64 `param:"event_id" validate:"required"`
	MemberID int64 `param:"member_id" validate:"required"`
}

type eventMemberListRequest struct {
	Namespace string `param:"namespace" validate:"required,username"`
	EventSlug string `param:"slug" validate:"required,eventslug"`
}

type eventGalleryListRequest struct {
	Namespace string `param:"namespace" validate:"required,username"`
	EventSlug string `param:"slug" validate:"required,eventslug"`
	Limit     int    `query:"limit" validate:"omitempty,gte=1,lte=100"`
	After     int64  `query:"after" validate:"omitempty,gte=0"`
}

type eventSelfUpdateRequest struct {
	Namespace  string  `param:"namespace" validate:"required,username"`
	EventSlug  string  `param:"slug" validate:"required,eventslug"`
	RSVPStatus *string `param:"rsvp_status" validate:"omitnil,rsvpstatus"`
}

func toTime(s string) time.Time {
	parsed, _ := time.Parse(time.RFC3339, s)
	return parsed // Validation already performed
}
