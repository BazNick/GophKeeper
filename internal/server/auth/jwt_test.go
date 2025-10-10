package auth

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTManager_Generate(t *testing.T) {
	manager := NewJWTManager("test-secret-key-12345", DefaultTokenDuration)

	userID := "user-123"
	username := "testuser"

	token, err := manager.Generate(userID, username)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestJWTManager_Verify(t *testing.T) {
	manager := NewJWTManager("test-secret-key-12345", DefaultTokenDuration)

	userID := "user-123"
	username := "testuser"

	t.Run("valid token", func(t *testing.T) {
		token, err := manager.Generate(userID, username)
		require.NoError(t, err)

		claims, err := manager.Verify(token)
		require.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
		assert.Equal(t, username, claims.Username)
	})

	t.Run("invalid token", func(t *testing.T) {
		invalidToken := "invalid.token.here"
		claims, err := manager.Verify(invalidToken)
		assert.Error(t, err)
		assert.Nil(t, claims)
		assert.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("token from different secret", func(t *testing.T) {
		differentManager := NewJWTManager("different-secret", DefaultTokenDuration)
		token, err := differentManager.Generate(userID, username)
		require.NoError(t, err)

		claims, err := manager.Verify(token)
		assert.Error(t, err)
		assert.Nil(t, claims)
		assert.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("expired token", func(t *testing.T) {
		shortDuration := 1 * time.Millisecond
		shortManager := NewJWTManager("test-secret-key-12345", shortDuration)

		token, err := shortManager.Generate(userID, username)
		require.NoError(t, err)

		time.Sleep(10 * time.Millisecond)

		claims, err := shortManager.Verify(token)
		assert.Error(t, err)
		assert.Nil(t, claims)
		assert.ErrorIs(t, err, ErrTokenExpired)
	})
}

func TestJWTManager_DefaultDuration(t *testing.T) {
	manager := NewJWTManager("test-secret-key-12345", 0)
	assert.Equal(t, DefaultTokenDuration, manager.tokenDuration)
}

func TestOTPManager_GenerateSecret(t *testing.T) {
	manager := NewOTPManager()

	secret, err := manager.GenerateSecret("testuser")
	require.NoError(t, err)
	assert.NotEmpty(t, secret)

	secret2, err := manager.GenerateSecret("testuser")
	require.NoError(t, err)
	assert.NotEqual(t, secret, secret2)
}

func TestOTPManager_ValidateOTP(t *testing.T) {
	manager := NewOTPManager()

	secret, err := manager.GenerateSecret("testuser")
	require.NoError(t, err)

	t.Run("valid OTP", func(t *testing.T) {
		code, err := totp.GenerateCode(secret, time.Now())
		require.NoError(t, err)

		valid, err := manager.ValidateOTP(code, secret)
		require.NoError(t, err)
		assert.True(t, valid)
	})

	t.Run("invalid OTP", func(t *testing.T) {
		invalidCode := "000000"

		valid, err := manager.ValidateOTP(invalidCode, secret)
		assert.Error(t, err)
		assert.False(t, valid)
		assert.ErrorIs(t, err, ErrInvalidOTP)
	})

	t.Run("expired OTP", func(t *testing.T) {
		oldTime := time.Now().Add(-5 * time.Minute)
		oldCode, err := totp.GenerateCode(secret, oldTime)
		require.NoError(t, err)

		valid, err := manager.ValidateOTP(oldCode, secret)
		assert.Error(t, err)
		assert.False(t, valid)
	})
}

func TestOTPManager_GenerateQRCode(t *testing.T) {
	manager := NewOTPManager()

	username := "testuser"
	secret := "JBSWY3DPEHPK3PXP"

	qrURL := manager.GenerateQRCode(username, secret)
	assert.Contains(t, qrURL, "otpauth://totp/")
	assert.Contains(t, qrURL, username)
	assert.Contains(t, qrURL, secret)
	assert.Contains(t, qrURL, OTPIssuer)
}

func TestTokenRoundTrip(t *testing.T) {
	manager := NewJWTManager("test-secret-key-12345", 1*time.Hour)

	testCases := []struct {
		name     string
		userID   string
		username string
	}{
		{
			name:     "regular user",
			userID:   "user-123",
			username: "john.doe",
		},
		{
			name:     "user with special characters",
			userID:   "user-456",
			username: "user@example.com",
		},
		{
			name:     "user with spaces",
			userID:   "user-789",
			username: "John Doe",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			token, err := manager.Generate(tc.userID, tc.username)
			require.NoError(t, err)
			assert.NotEmpty(t, token)

			claims, err := manager.Verify(token)
			require.NoError(t, err)
			assert.Equal(t, tc.userID, claims.UserID)
			assert.Equal(t, tc.username, claims.Username)
			assert.Equal(t, OTPIssuer, claims.Issuer)
			assert.True(t, claims.ExpiresAt.After(time.Now()))
		})
	}
}
