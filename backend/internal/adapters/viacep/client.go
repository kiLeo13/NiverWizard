package viacep

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"niverwizard/internal/domain/postalcode"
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

func (c *Client) FindByCEP(ctx context.Context, postalCode postalcode.PostalCode) (*postalcode.Details, error) {
	if !postalCode.IsValid() {
		return nil, postalcode.ErrInvalidPostalCode // I really hope this condition is never met
	}

	route := c.baseURL + fmt.Sprintf(routeLookup, postalCode)
	req, err := http.NewRequestWithContext(ctx, "GET", route, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create http request: %v", postalcode.ErrLookupUnavailable, err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: viacep request failed: %v", postalcode.ErrLookupUnavailable, err)
	}
	defer resp.Body.Close()

	return handleResponse(resp.Body, resp.StatusCode)
}

func handleResponse(body io.ReadCloser, status int) (*postalcode.Details, error) {
	if status != http.StatusOK {
		return nil, fmt.Errorf("%w: viacep request failed with status code %d", postalcode.ErrLookupUnavailable, status)
	}

	bytes, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("%w: could not read response body: %v", postalcode.ErrLookupUnavailable, err)
	}

	var resp detailsResponse
	if err = json.Unmarshal(bytes, &resp); err != nil {
		return nil, fmt.Errorf("%w: could not parse response body: %v", postalcode.ErrLookupUnavailable, err)
	}

	if resp.Error {
		return nil, postalcode.ErrNotFound
	}
	return resp.toDomain(), nil
}
