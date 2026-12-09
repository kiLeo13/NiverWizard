package postalcode

import "context"

type Finder interface {
	FindByCEP(ctx context.Context, pc PostalCode) (*Details, error)
}
