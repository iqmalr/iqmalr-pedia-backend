package randtoken

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateHex returns a cryptographically random hex string of byteSize bytes (output length = byteSize*2).
func GenerateHex(byteSize int) (string, error) {
	b := make([]byte, byteSize)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
