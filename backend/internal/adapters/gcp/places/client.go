package googleplaces

import (
	places "cloud.google.com/go/maps/places/apiv1"
	"cloud.google.com/go/maps/places/apiv1/placespb"
	"context"
	"errors"
	"fmt"
	"google.golang.org/api/option"
	"google.golang.org/grpc/metadata"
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
	"places.formattedAddress",
	"places.googleMapsUri",
	"places.postalAddress.postalCode",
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
	return &location.PlaceCandidate{
		ID:         p.GetId(),
		Name:       p.GetDisplayName().GetText(),
		PostalCode: p.GetPostalAddress().GetPostalCode(),
	}
}
