package password

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHash_Success(t *testing.T) {
	plain := "mySecurePassword123"
	hash, err := Hash(plain)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, plain, hash)
	// Hash harus berbeda setiap kali (bcrypt menggunakan salt)
	hash2, err := Hash(plain)
	require.NoError(t, err)
	assert.NotEqual(t, hash, hash2)
}

func TestHash_EmptyString(t *testing.T) {
	hash, err := Hash("")
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
}

func TestCompare_Match(t *testing.T) {
	plain := "password123"
	hash, err := Hash(plain)
	require.NoError(t, err)
	assert.True(t, Compare(hash, plain))
}

func TestCompare_NoMatch(t *testing.T) {
	plain := "password123"
	hash, err := Hash(plain)
	require.NoError(t, err)
	assert.False(t, Compare(hash, "wrongpassword"))
	assert.False(t, Compare(hash, ""))
	assert.False(t, Compare("", plain))
}

func TestCompare_InvalidHash(t *testing.T) {
	// Compare dengan hash yang bukan bcrypt valid harus aman (return false)
	assert.False(t, Compare("not-a-valid-bcrypt-hash", "password"))
}
