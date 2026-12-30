package event

import (
	"niverwizard/internal/optional"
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
	AllowsUploads   bool
	StartsAt        time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time

	Location *Location
}

type CreateParams struct {
	OwnerID       int64
	Slug          string
	Name          string
	IsDraft       bool
	PlaylistURL   *string
	AllowsUploads bool
	StartsAt      time.Time

	Location *Location
}

type UpdateParams struct {
	ActorID    int64
	Namespace  string
	LookupSlug string

	Slug          optional.Value[string]
	Name          optional.Value[string]
	IsDraft       optional.Value[bool]
	PlaylistURL   optional.Value[string]
	AllowsUploads optional.Value[bool]
	StartsAt      optional.Value[time.Time]
	Location      optional.Value[Location]
	Overview      optional.Value[richtext.Document]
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
