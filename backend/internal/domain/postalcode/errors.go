package postalcode

import "errors"

var (
	ErrInvalidPostalCode = errors.New("invalid postal code")
	ErrLookupUnavailable = errors.New("lookup unavailable")
	ErrNotFound          = errors.New("not found")
)
