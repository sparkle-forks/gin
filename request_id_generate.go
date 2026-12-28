package gin

import (
	"crypto/rand"
	"encoding/hex"
)

const generatedRequestIDBytes = 16

// NewRequestID returns a random request ID of 32 hexadecimal characters.
func NewRequestID() string {
	randomBytes := make([]byte, generatedRequestIDBytes)
	// crypto/rand.Read never returns an error since Go 1.24; it stops the program instead.
	_, _ = rand.Read(randomBytes)
	return hex.EncodeToString(randomBytes)
}
