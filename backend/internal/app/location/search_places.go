package location

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const resultLimit = 10

var ErrEmptyPlaceQuery = errors.New("empty place query")

type PlaceSearcher interface {
	SearchText(ctx context.Context, query string, limit int) ([]*PlaceCandidate, error)
}

type PlaceCandidate struct {
	ID           string
	Name         string
	Street       string
	Number       string
	Neighborhood string
	City         string
	State        string
	PostalCode   string
	Latitude     *float64
	Longitude    *float64
	MapsCID      string
}

type SearchPlacesInput struct {
	Query string
	Limit int
}

type SearchPlacesUseCase struct {
	searcher PlaceSearcher
}

func NewSearchPlacesUseCase(searcher PlaceSearcher) *SearchPlacesUseCase {
	return &SearchPlacesUseCase{searcher: searcher}
}

func (uc *SearchPlacesUseCase) Execute(ctx context.Context, q *SearchPlacesInput) ([]*PlaceCandidate, error) {
	query := strings.TrimSpace(q.Query)
	if query == "" {
		return nil, ErrEmptyPlaceQuery
	}

	limit := q.Limit
	if limit <= 0 || limit > resultLimit {
		limit = resultLimit
	}

	results, err := uc.searcher.SearchText(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search places: %w", err)
	}
	return results, nil
}
