package argon2id

import (
	"context"
	"fmt"
	"github.com/alexedwards/argon2id"
)

type Hasher struct {
	params  *argon2id.Params
	hashSem chan struct{}
}

func NewHasher() *Hasher {
	return &Hasher{
		params: &argon2id.Params{
			Memory:      32 * 1024, // 32 MB
			Iterations:  2,
			Parallelism: 1,
			SaltLength:  16,
			KeyLength:   32,
		},
		// Cap Argon2id allocations to 128 MiB max
		hashSem: make(chan struct{}, 4),
	}
}

func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	select {
	case h.hashSem <- struct{}{}:
		defer func() { <-h.hashSem }()
	case <-ctx.Done():
		return "", ctx.Err()
	}

	hash, err := argon2id.CreateHash(password, h.params)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

func (h *Hasher) Verify(ctx context.Context, hash, password string) (bool, error) {
	select {
	case h.hashSem <- struct{}{}:
		defer func() { <-h.hashSem }()
	case <-ctx.Done():
		return false, ctx.Err()
	}

	ok, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("compare password: %w", err)
	}
	return ok, nil
}
