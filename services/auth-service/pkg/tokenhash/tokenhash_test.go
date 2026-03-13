package tokenhash

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHash_Deterministic(t *testing.T) {
	token := "my-refresh-token-value"
	h1 := Hash(token)
	h2 := Hash(token)
	assert.Equal(t, h1, h2)
}

func TestHash_Length(t *testing.T) {
	// SHA256 produces 32 bytes = 64 hex chars
	h := Hash("any-token")
	assert.Len(t, h, 64)
	_, err := hex.DecodeString(h)
	assert.NoError(t, err)
}

func TestHash_DifferentInputDifferentOutput(t *testing.T) {
	h1 := Hash("token-a")
	h2 := Hash("token-b")
	assert.NotEqual(t, h1, h2)
}

func TestHash_EmptyString(t *testing.T) {
	h := Hash("")
	assert.Len(t, h, 64)
	// SHA256 of empty string is known value
	expected := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	assert.Equal(t, expected, h)
}
