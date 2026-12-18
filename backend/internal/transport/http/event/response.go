package httpevent

import (
	"fmt"
	"net/url"
	"niverwizard/internal/domain/event"
	"niverwizard/internal/richtext"
	"niverwizard/internal/transport/http/location"
	"strconv"
	"time"
)

const (
	mapsEmbedURLTemplate  = "https://maps.google.com/maps?q=%s&z=16&output=embed"
	mapsSearchURLTemplate = "https://www.google.com/maps/search/?api=1&query=%s"
	addressQueryTemplate  = "%s, %s - %s, %s - %s, %s"
)

type EventResponse struct {
	ID          string             `json:"id"`
	OwnerID     string             `json:"owner_id"`
	Slug        string             `json:"slug"`
	Name        string             `json:"name"`
	Overview    *richtext.Document `json:"overview"`
	PlaylistURL *string            `json:"playlist_url"`
	IsDraft     *bool              `json:"is_draft,omitempty"`
	StartsAt    string             `json:"starts_at"`
	CreatedAt   string             `json:"created_at"`
	UpdatedAt   string             `json:"updated_at"`

	UserRole string            `json:"user_role"`
	Location *LocationResponse `json:"location"`
}

func fromEventDomain(e *event.Event, role event.Role) *EventResponse {
	if e == nil {
		return nil
	}

	return &EventResponse{
		ID:          strconv.FormatInt(e.ID, 10),
		OwnerID:     strconv.FormatInt(e.OwnerID, 10),
		Slug:        e.Slug,
		Name:        e.Name,
		Overview:    e.Overview,
		PlaylistURL: e.PlaylistURL,
		IsDraft:     e.IsDraft,
		StartsAt:    e.StartsAt.UTC().Format(time.RFC3339),
		CreatedAt:   e.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   e.UpdatedAt.UTC().Format(time.RFC3339),

		UserRole: string(role),
		Location: fromLocationDomain(e.Location),
	}
}

type LocationResponse struct {
	EmbedURL string `json:"embed_url"`
	MapsURL  string `json:"maps_url"`
	*httplocation.Place
}

func fromLocationDomain(l *event.Location) *LocationResponse {
	if l == nil {
		return nil
	}

	return &LocationResponse{
		Place:    httplocation.FromPlaceDomain(l),
		EmbedURL: buildEmbedURL(l),
		MapsURL:  buildMapsURL(l),
	}
}

type eventListResponse struct {
	Events  []*EventResponse `json:"events"`
	HasMore bool             `json:"has_more"`
}

func fromListResultDomain(l *event.ListResult) *eventListResponse {
	if l == nil {
		return nil
	}

	events := make([]*EventResponse, len(l.Events))
	for i, e := range l.Events {
		events[i] = fromEventDomain(e, "")
	}
	return &eventListResponse{
		Events:  events,
		HasMore: l.HasMore,
	}
}

func buildEmbedURL(l *event.Location) string {
	q := buildLocationQuery(l)
	if q == "" {
		return ""
	}
	return fmt.Sprintf(mapsEmbedURLTemplate, q)
}

func buildMapsURL(l *event.Location) string {
	q := buildLocationQuery(l)
	if q == "" {
		return ""
	}
	return fmt.Sprintf(mapsSearchURLTemplate, q)
}

func buildLocationQuery(l *event.Location) string {
	if l.Latitude != nil && l.Longitude != nil {
		return fmt.Sprintf("%.6f,%.6f", *l.Latitude, *l.Longitude)
	}
	if l.Address != nil {
		a := l.Address
		raw := fmt.Sprintf(addressQueryTemplate, a.Street, a.Number, a.Neighborhood, a.City, a.State, a.ZipCode)
		return url.QueryEscape(raw)
	}
	return ""
}
