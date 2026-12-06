package pkg

import (
	"crypto/rand"
	"encoding/hex"
)

// NewID generates a compact, URL-safe 24-character unique identifier.
func NewID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
