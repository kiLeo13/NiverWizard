package postalcode

import "context"

type Service struct {
	lookup Finder
}

func NewService(lookup Finder) *Service {
	return &Service{lookup: lookup}
}

func (s *Service) FindByCEP(ctx context.Context, postalCode PostalCode) (*Details, error) {
	if !postalCode.IsValid() {
		return nil, ErrInvalidPostalCode
	}
	return s.lookup.FindByCEP(ctx, postalCode)
}
