package httpevent

import (
	"niverwizard/internal/domain/event"
	"niverwizard/internal/optional"
	"niverwizard/internal/richtext"
	"niverwizard/internal/transport/http/location"
	"time"
)

const overviewMaxChars = 12_000

type EventCreateRequest struct {
	Slug          string              `json:"slug" validate:"required,eventslug"`
	Name          string              `json:"name" validate:"required,gte=3,lte=64"`
	IsDraft       *bool               `json:"is_draft" validate:"required"`
	PlaylistURL   *string             `json:"playlist_url" validate:"omitnil,spotify_playlist"`
	AllowsUploads *bool               `json:"allows_uploads" validate:"required"`
	StartsAt      string              `json:"starts_at" validate:"required,iso8601"`
	Location      *httplocation.Place `json:"location" validate:"omitnil"`
}

func (e *EventCreateRequest) toDomain(ownerID int64) *event.CreateParams {
	var loc *event.Location
	if e.Location != nil {
		loc = e.Location.ToDomain()
	}

	return &event.CreateParams{
		OwnerID:       ownerID,
		Slug:          e.Slug,
		Name:          e.Name,
		IsDraft:       *e.IsDraft,
		PlaylistURL:   e.PlaylistURL,
		AllowsUploads: *e.AllowsUploads,
		StartsAt:      toTime(e.StartsAt),

		Location: loc,
	}
}

type EventUpdateRequest struct {
	Namespace     string                             `json:"-" param:"namespace" validate:"required,username"`
	LookupSlug    string                             `json:"-" param:"slug" validate:"required,eventslug"`
	Slug          optional.Value[string]             `json:"slug" validate:"notnil,omitnil,eventslug"`
	Name          optional.Value[string]             `json:"name" validate:"notnil,omitnil,gte=3,lte=64"`
	IsDraft       optional.Value[bool]               `json:"is_draft" validate:"notnil"`
	PlaylistURL   optional.Value[string]             `json:"playlist_url" validate:"omitnil,spotify_playlist"`
	AllowsUploads optional.Value[bool]               `json:"allows_uploads" validate:"notnil"`
	StartsAt      optional.Value[string]             `json:"starts_at" validate:"notnil,omitnil,iso8601"`
	Location      optional.Value[httplocation.Place] `json:"location" validate:"omitnil"`
	Overview      optional.Value[richtext.Document]  `json:"overview"`
}

func (r *EventUpdateRequest) toDomain(actorID int64) (*event.UpdateParams, error) {
	params := &event.UpdateParams{
		ActorID:       actorID,
		Namespace:     r.Namespace,
		LookupSlug:    r.LookupSlug,
		Slug:          r.Slug,
		Name:          r.Name,
		IsDraft:       r.IsDraft,
		PlaylistURL:   r.PlaylistURL,
		AllowsUploads: r.AllowsUploads,
		StartsAt:      optional.Map(r.StartsAt, toTime),
		Location: optional.Map(r.Location, func(p httplocation.Place) event.Location {
			if loc := p.ToDomain(); loc != nil {
				return *loc
			}
			return event.Location{}
		}),
	}

	overview, err := optional.MapErr(r.Overview, func(doc richtext.Document) (richtext.Document, error) {
		return doc, doc.Validate(richtext.Options{MaxChars: overviewMaxChars})
	})
	if err != nil {
		return nil, err
	}
	params.Overview = overview
	return params, nil
}

func (r *EventUpdateRequest) UnmarshalJSON(data []byte) error {
	decoded := EventUpdateRequest{
		Namespace:  r.Namespace,
		LookupSlug: r.LookupSlug,
	}
	if err := optional.UnmarshalObject(data,
		optional.Field("slug", &decoded.Slug),
		optional.Field("name", &decoded.Name),
		optional.Field("is_draft", &decoded.IsDraft),
		optional.Field("playlist_url", &decoded.PlaylistURL),
		optional.Field("allows_uploads", &decoded.AllowsUploads),
		optional.Field("starts_at", &decoded.StartsAt),
		optional.Field("location", &decoded.Location),
		optional.Field("overview", &decoded.Overview),
	); err != nil {
		return err
	}
	*r = decoded
	return nil
}

type eventListRequest struct {
	Namespace string `json:"-" param:"namespace" validate:"required,username"`
	Limit     int    `json:"-" query:"limit" validate:"gte=1,lte=100"`
	After     int64  `json:"-" query:"after" validate:"omitempty,gte=0"`
}

type eventGetRequest struct {
	Namespace string `json:"-" param:"namespace" validate:"required,username"`
	Slug      string `json:"-" param:"slug" validate:"required,eventslug"`
}

type eventDeleteRequest struct {
	Namespace string `json:"-" param:"namespace" validate:"required,username"`
	Slug      string `json:"-" param:"slug" validate:"required,eventslug"`
}

type eventMemberToggleRequest struct {
	Namespace string `json:"-" param:"namespace" validate:"required,username"`
	Slug      string `json:"-" param:"slug" validate:"required,eventslug"`
	MemberID  int64  `json:"-" param:"member_id" validate:"required"`
}

type eventMemberListRequest struct {
	Namespace string `json:"-" param:"namespace" validate:"required,username"`
	EventSlug string `json:"-" param:"slug" validate:"required,eventslug"`
}

type eventGalleryListRequest struct {
	Namespace string `json:"-" param:"namespace" validate:"required,username"`
	EventSlug string `json:"-" param:"slug" validate:"required,eventslug"`
	Limit     int    `json:"-" query:"limit" validate:"gte=1,lte=100"`
	After     int64  `json:"-" query:"after" validate:"omitempty,gte=0"`
}

type eventSelfUpdateRequest struct {
	Namespace  string                 `json:"-" param:"namespace" validate:"required,username"`
	EventSlug  string                 `json:"-" param:"slug" validate:"required,eventslug"`
	RSVPStatus optional.Value[string] `json:"rsvp_status" validate:"notnil,omitnil,rsvpstatus"`
}

func (r *eventSelfUpdateRequest) UnmarshalJSON(data []byte) error {
	decoded := eventSelfUpdateRequest{
		Namespace: r.Namespace,
		EventSlug: r.EventSlug,
	}
	if err := optional.UnmarshalObject(data, optional.Field("rsvp_status", &decoded.RSVPStatus)); err != nil {
		return err
	}
	*r = decoded
	return nil
}

func toTime(s string) time.Time {
	parsed, _ := time.Parse(time.RFC3339, s)
	return parsed // Validation already performed
}
