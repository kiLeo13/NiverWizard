package sha256

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
)

type Hasher struct {
	pepper []byte
}

func NewHasher(pepper []byte) (*Hasher, error) {
	if len(pepper) != 0 && len(pepper) < 32 {
		return nil, errors.New("pepper must be at least 32 bytes long")
	}
	return &Hasher{pepper: bytes.Clone(pepper)}, nil
}

func (h *Hasher) Hash(rawToken string) string {
	if len(h.pepper) == 0 {
		sum := sha256.Sum256([]byte(rawToken))
		return hex.EncodeToString(sum[:])
	}

	mac := hmac.New(sha256.New, h.pepper)
	mac.Write([]byte(rawToken))
	return hex.EncodeToString(mac.Sum(nil))
}

func (h *Hasher) Verify(hash string, rawToken string) bool {
	expected := h.Hash(rawToken)
	return subtle.ConstantTimeCompare([]byte(hash), []byte(expected)) == 1
}
