package event

import (
	"niverwizard/internal/richtext"
	"regexp"
	"strings"
	"time"
)

const (
	spotifyBaseURLPlaylists = "https://open.spotify.com/playlist/"

	// maxStorageBytes is the initial storage limit (500 MiB).
	// When validating storage, other packages should use Event.MaxStorageBytes
	// loaded from the database instead.
	maxStorageBytes int64 = 500 * 1024 * 1024
)

var spotifyPlaylistRegex = regexp.MustCompile(
	`^https://open\.spotify\.com/(?:intl-[a-zA-Z-]+/)?playlist/([a-zA-Z0-9]{22})(?:\?.*)?$`,
)

type Event struct {
	ID              int64
	OwnerID         int64
	Slug            string
	Name            string
	Overview        *richtext.Document
	PlaylistURL     *string
	IsDraft         *bool
	MaxStorageBytes *int64
	StartsAt        time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time

	Location *Location
}

type CreateParams struct {
	OwnerID     int64
	Slug        string
	Name        string
	IsDraft     bool
	PlaylistURL *string
	StartsAt    time.Time

	Location *Location
}

// UpdateField distinguishes an omitted field from an explicit null value.
// A nil Value clears nullable event fields when Set is true.
type UpdateField[T any] struct {
	Set   bool
	Value *T
}

type UpdateParams struct {
	ActorID int64
	EventID int64

	Slug        UpdateField[string]
	Name        UpdateField[string]
	IsDraft     UpdateField[bool]
	PlaylistURL UpdateField[string]
	StartsAt    UpdateField[time.Time]
	Location    UpdateField[Location]
	Overview    UpdateField[richtext.Document]
}

// Sanitize normalizes PlaylistURL to its canonical Spotify playlist URL when valid.
func (p *CreateParams) Sanitize() {
	if p.PlaylistURL == nil {
		return
	}

	trimmed := strings.TrimSpace(*p.PlaylistURL)
	matches := spotifyPlaylistRegex.FindStringSubmatch(trimmed)
	if len(matches) < 2 {
		return
	}

	clean := spotifyBaseURLPlaylists + matches[1]
	p.PlaylistURL = &clean
}

type Location struct {
	Name        string
	IsSensitive *bool
	Address     *Address
	Latitude    *float64
	Longitude   *float64
}

type Address struct {
	City         string
	State        string
	Street       string
	Neighborhood string
	Number       string
	ZipCode      string
}
