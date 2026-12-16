package httpevent

import (
	"niverwizard/internal/domain/event"
	"time"
)

type EventCreateRequest struct {
	Slug         string           `json:"slug" validate:"required,eventslug"`
	Name         string           `json:"name" validate:"required,gte=3,lte=64"`
	IsDraft      bool             `json:"is_draft"`
	PlaylistURL  *string          `json:"playlist_url" validate:"omitnil,spotify_playlist"`
	StartsAt     string           `json:"starts_at" validate:"required,iso8601"`
	RSVPDeadline *string          `json:"rsvp_deadline" validate:"omitnil,iso8601"`
	Location     *LocationRequest `json:"location" validate:"omitnil"`
}

func (e *EventCreateRequest) toDomain() *event.CreateParams {
	var loc *event.Location
	if e.Location != nil {
		loc = e.Location.toDomain()
	}

	return &event.CreateParams{
		Slug:        e.Slug,
		Name:        e.Name,
		IsDraft:     e.IsDraft,
		PlaylistURL: e.PlaylistURL,
		StartsAt:    toTime(e.StartsAt),

		Location: loc,
	}
}

type LocationRequest struct {
	Name        string   `json:"name" validate:"required,gte=3,lte=64"`
	IsSensitive bool     `json:"is_sensitive"`
	Address     *Address `json:"address" validate:"required"`
	MapsURL     *string  `json:"maps_url" validate:"omitempty,url"`
}

func (e *LocationRequest) toDomain() *event.Location {
	var addr *event.Address
	if e.Address != nil {
		addr = e.Address.toDomain()
	}

	return &event.Location{
		Name:        e.Name,
		IsSensitive: &e.IsSensitive,
		Address:     addr,
		MapsURL:     e.MapsURL,
	}
}

func toTime(s string) time.Time {
	parsed, _ := time.Parse(time.RFC3339, s)
	return parsed // Validation already performed
}
