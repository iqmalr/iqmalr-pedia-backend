package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewManager(t *testing.T) {
	m := NewManager("access-secret", "refresh-secret", 15*time.Minute, 7*24*time.Hour)
	require.NotNil(t, m)
	assert.Equal(t, int64(900), m.AccessExpirySeconds())
}

func TestParseExpiry_Success(t *testing.T) {
	d, err := ParseExpiry("15m")
	require.NoError(t, err)
	assert.Equal(t, 15*time.Minute, d)

	d, err = ParseExpiry("1h")
	require.NoError(t, err)
	assert.Equal(t, time.Hour, d)

	d, err = ParseExpiry("168h") // 7 days
	require.NoError(t, err)
	assert.Equal(t, 168*time.Hour, d)
}

func TestParseExpiry_Invalid(t *testing.T) {
	_, err := ParseExpiry("invalid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse expiry")
}

func TestManager_CreateAccessToken_Success(t *testing.T) {
	m := NewManager("test-access-secret", "test-refresh-secret", 15*time.Minute, 24*time.Hour)
	userID := uuid.Must(uuid.NewV7())
	email := "user@example.com"
	role := "customer"

	token, exp, err := m.CreateAccessToken(userID, email, role)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.False(t, exp.IsZero())
	assert.True(t, exp.After(time.Now()))
}

func TestManager_CreateRefreshToken_Success(t *testing.T) {
	m := NewManager("test-access-secret", "test-refresh-secret", 15*time.Minute, 24*time.Hour)
	userID := uuid.Must(uuid.NewV7())

	token, exp, err := m.CreateRefreshToken(userID)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.False(t, exp.IsZero())
	assert.True(t, exp.After(time.Now()))
}

func TestManager_ValidateAccessToken_RoundTrip(t *testing.T) {
	m := NewManager("secret-key", "refresh-key", 15*time.Minute, 24*time.Hour)
	userID := uuid.Must(uuid.NewV7())
	email := "user@example.com"
	role := "vendor"

	token, _, err := m.CreateAccessToken(userID, email, role)
	require.NoError(t, err)

	claims, err := m.ValidateAccessToken(token)
	require.NoError(t, err)
	assert.Equal(t, "iqmalr-access", claims.Issuer)
	assert.Equal(t, userID.String(), claims.Subject)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
}

func TestManager_ValidateAccessToken_Invalid(t *testing.T) {
	m := NewManager("secret-key", "refresh-key", 15*time.Minute, 24*time.Hour)

	_, err := m.ValidateAccessToken("invalid-token")
	assert.Error(t, err)

	// Token signed with wrong secret
	other := NewManager("other-secret", "refresh-key", 15*time.Minute, 24*time.Hour)
	token, _, _ := other.CreateAccessToken(uuid.Must(uuid.NewV7()), "a@b.com", "customer")
	_, err = m.ValidateAccessToken(token)
	assert.Error(t, err)
}

func TestManager_ValidateRefreshToken_RoundTrip(t *testing.T) {
	m := NewManager("access-key", "refresh-secret", 15*time.Minute, 24*time.Hour)
	userID := uuid.Must(uuid.NewV7())

	token, _, err := m.CreateRefreshToken(userID)
	require.NoError(t, err)

	claims, err := m.ValidateRefreshToken(token)
	require.NoError(t, err)
	assert.Equal(t, userID.String(), claims.Subject)
}

func TestManager_ValidateRefreshToken_Invalid(t *testing.T) {
	m := NewManager("access-key", "refresh-secret", 15*time.Minute, 24*time.Hour)

	_, err := m.ValidateRefreshToken("invalid-refresh")
	assert.Error(t, err)
}

func TestManager_AccessExpirySeconds(t *testing.T) {
	m := NewManager("a", "r", 10*time.Minute, time.Hour)
	assert.Equal(t, int64(600), m.AccessExpirySeconds())
}
