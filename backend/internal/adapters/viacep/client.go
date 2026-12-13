package viacep

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"niverwizard/internal/app/location"
)

type Client struct {
	client  *http.Client
	baseURL string
}

func NewClient() *Client {
	return &Client{
		client:  new(http.Client),
		baseURL: "https://viacep.com.br",
	}
}

func (c *Client) FindByPostalCode(ctx context.Context, pc location.PostalCode) (*location.PostalCodeDetails, error) {
	if !pc.IsValid() {
		return nil, location.ErrInvalidPostalCode // I really hope this condition is never met
	}

	route := c.baseURL + fmt.Sprintf(routeLookup, pc)
	req, err := http.NewRequestWithContext(ctx, "GET", route, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create http request: %v", location.ErrLookupUnavailable, err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: viacep request failed: %v", location.ErrLookupUnavailable, err)
	}
	defer resp.Body.Close()

	return handleResponse(resp.Body, resp.StatusCode)
}

func handleResponse(body io.ReadCloser, status int) (*location.PostalCodeDetails, error) {
	if status != http.StatusOK {
		return nil, fmt.Errorf("%w: viacep request failed with status code %d", location.ErrLookupUnavailable, status)
	}

	bytes, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("%w: could not read response body: %v", location.ErrLookupUnavailable, err)
	}

	var resp detailsResponse
	if err = json.Unmarshal(bytes, &resp); err != nil {
		return nil, fmt.Errorf("%w: could not parse response body: %v", location.ErrLookupUnavailable, err)
	}

	if resp.Error {
		return nil, location.ErrNotFound
	}
	return resp.toDomain(), nil
}
