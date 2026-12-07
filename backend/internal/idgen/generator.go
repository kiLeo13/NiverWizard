package idgen

type ID int64

type Generator interface {
	NewID() ID
}
