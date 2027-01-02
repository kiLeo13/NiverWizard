package googleplaces

import (
	places "cloud.google.com/go/maps/places/apiv1"
	"cloud.google.com/go/maps/places/apiv1/placespb"
	"context"
	"errors"
	"fmt"
	"google.golang.org/api/option"
	"google.golang.org/grpc/metadata"
	"net/url"
	"niverwizard/internal/app/location"
	"niverwizard/internal/config"
	"strings"
	"time"
)

var ErrInvalidTimeout = errors.New("invalid timeout, cannot be <= 0")

var searchFieldMask = strings.Join([]string{
	"places.id",
	"places.displayName",
	"places.location",
	"places.addressComponents",
	"places.googleMapsUri",
}, ",")

type Client struct {
	client  *places.Client
	timeout time.Duration
}

func NewClient(cfg config.PlacesConfig) (*Client, error) {
	if cfg.Timeout <= 0 {
		return nil, ErrInvalidTimeout
	}

	ctx := context.Background()
	c, err := places.NewClient(ctx, option.WithAPIKey(cfg.APIKey))
	if err != nil {
		return nil, fmt.Errorf("create google places client: %w", err)
	}
	return &Client{
		client:  c,
		timeout: cfg.Timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.client.Close()
}

func (c *Client) SearchText(ctx context.Context, query string, limit int) ([]*location.PlaceCandidate, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	ctx = metadata.AppendToOutgoingContext(ctx, "x-goog-fieldmask", searchFieldMask)

	resp, err := c.client.SearchText(ctx, &placespb.SearchTextRequest{
		TextQuery:      query,
		MaxResultCount: int32(limit),
		RegionCode:     "BR",
	})
	if err != nil {
		return nil, fmt.Errorf("google places search text: %w", err)
	}

	raw := resp.GetPlaces()
	candidates := make([]*location.PlaceCandidate, 0, len(raw))
	for _, p := range raw {
		candidates = append(candidates, toCandidate(p))
	}
	return candidates, nil
}

func toCandidate(p *placespb.Place) *location.PlaceCandidate {
	c := &location.PlaceCandidate{
		ID:      strings.TrimSpace(p.GetId()),
		Name:    p.GetDisplayName().GetText(),
		MapsCID: extractMapsCID(p.GetGoogleMapsUri()),
	}

	if loc := p.GetLocation(); loc != nil {
		lat, lnt := loc.GetLatitude(), loc.GetLongitude()
		c.Latitude = &lat
		c.Longitude = &lnt
	}

	for _, comp := range p.GetAddressComponents() {
		for _, t := range comp.GetTypes() {
			switch t {
			case "route":
				if c.Street == "" {
					c.Street = comp.GetLongText()
				}
			case "street_number":
				if c.Number == "" {
					c.Number = comp.GetLongText()
				}
			case "sublocality_level_1", "sublocality", "neighborhood":
				if c.Neighborhood == "" {
					c.Neighborhood = comp.GetLongText()
				}
			case "administrative_area_level_2":
				c.City = comp.GetLongText()
			case "locality":
				if c.City == "" {
					c.City = comp.GetLongText()
				}
			case "administrative_area_level_1":
				if c.State == "" {
					c.State = comp.GetShortText() // "SP", "RJ", etc.
				}
			case "postal_code":
				if c.PostalCode == "" {
					c.PostalCode = normalizePostalCode(comp.GetLongText())
				}
			}
		}
	}

	return c
}

func extractMapsCID(rawURL string) string {
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	cid := strings.TrimSpace(u.Query().Get("cid"))
	if !isASCIIUint(cid) {
		return ""
	}
	return cid
}

func isASCIIUint(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func normalizePostalCode(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
