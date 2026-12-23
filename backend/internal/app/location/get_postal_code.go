package location

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const postalCodeLength = 8

var (
	ErrInvalidPostalCode = errors.New("invalid postal code")
	ErrLookupUnavailable = errors.New("lookup unavailable")
	ErrNotFound          = errors.New("not found")
)

type PostalCode string

func (p PostalCode) IsValid() bool {
	return len(p) == postalCodeLength
}

type PostalCodeFinder interface {
	FindByPostalCode(ctx context.Context, code PostalCode) (*PostalCodeDetails, error)
}

type PostalCodeDetails struct {
	PostalCode   string
	Street       string
	Neighborhood string
	City         string
	State        string
	Complement   string
}

type GetPostalCodeInput struct {
	PostalCode PostalCode
}

type GetPostalCodeUseCase struct {
	finder PostalCodeFinder
}

func NewGetPostalCodeUseCase(finder PostalCodeFinder) *GetPostalCodeUseCase {
	return &GetPostalCodeUseCase{finder: finder}
}

func (uc *GetPostalCodeUseCase) Execute(ctx context.Context, q *GetPostalCodeInput) (*PostalCodeDetails, error) {
	cep := normalizeCEP(q.PostalCode)
	if len(cep) != postalCodeLength {
		return nil, ErrInvalidPostalCode
	}

	details, err := uc.finder.FindByPostalCode(ctx, cep)
	if err != nil {
		return nil, fmt.Errorf("find postal code: %w", err)
	}
	return details, nil
}

func normalizeCEP(raw PostalCode) PostalCode {
	var b strings.Builder
	b.Grow(8)
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return PostalCode(b.String())
}
