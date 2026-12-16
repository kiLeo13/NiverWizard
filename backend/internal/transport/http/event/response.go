package httpevent

import (
	"niverwizard/internal/domain/event"
	"niverwizard/internal/richtext"
	"time"
)

type EventResponse struct {
	ID          int64              `json:"id"`
	OwnerID     int64              `json:"owner_id"`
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
		ID:          e.ID,
		OwnerID:     e.OwnerID,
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
	Name        string   `json:"name"`
	IsSensitive *bool    `json:"is_sensitive,omitempty"`
	Address     *Address `json:"address"`
	MapsURL     *string  `json:"maps_url"`
}

func fromLocationDomain(l *event.Location) *LocationResponse {
	if l == nil {
		return nil
	}

	return &LocationResponse{
		Name:        l.Name,
		IsSensitive: l.IsSensitive,
		Address:     fromAddressDomain(l.Address),
		MapsURL:     l.MapsURL,
	}
}
