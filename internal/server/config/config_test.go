package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-for-testing")
	os.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")
	defer func() {
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("ENCRYPTION_KEY")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.NotNil(t, cfg)
	assert.Equal(t, "test-secret-key-for-testing", cfg.Auth.JWTSecret)
	assert.Equal(t, "12345678901234567890123456789012", cfg.Auth.EncryptionKey)
}

func TestLoadConfigDefaults(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	os.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")
	defer func() {
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("ENCRYPTION_KEY")
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, "50051", cfg.Server.Port)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, "5432", cfg.Database.Port)
	assert.Equal(t, "gophkeeper", cfg.Database.DBName)
	assert.Equal(t, 24*time.Hour, cfg.Auth.TokenDuration)
}

func TestLoadConfigMissingJWTSecret(t *testing.T) {
	os.Unsetenv("JWT_SECRET")
	os.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")
	defer os.Unsetenv("ENCRYPTION_KEY")

	cfg, err := Load()
	assert.Error(t, err)
	assert.Nil(t, cfg)
	assert.Contains(t, err.Error(), "JWT_SECRET")
}

func TestLoadConfigMissingEncryptionKey(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	os.Unsetenv("ENCRYPTION_KEY")
	defer os.Unsetenv("JWT_SECRET")

	cfg, err := Load()
	assert.Error(t, err)
	assert.Nil(t, cfg)
	assert.Contains(t, err.Error(), "ENCRYPTION_KEY")
}

func TestLoadConfigInvalidEncryptionKeyLength(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	os.Setenv("ENCRYPTION_KEY", "short")
	defer func() {
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("ENCRYPTION_KEY")
	}()

	cfg, err := Load()
	assert.Error(t, err)
	assert.Nil(t, cfg)
	assert.Contains(t, err.Error(), "32 characters")
}

func TestLoadConfigCustomValues(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	os.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")
	os.Setenv("SERVER_HOST", "127.0.0.1")
	os.Setenv("SERVER_PORT", "8080")
	os.Setenv("DB_HOST", "db.example.com")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_NAME", "mydb")
	os.Setenv("TOKEN_DURATION", "48h")

	defer func() {
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("ENCRYPTION_KEY")
		os.Unsetenv("SERVER_HOST")
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_NAME")
		os.Unsetenv("TOKEN_DURATION")
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "127.0.0.1", cfg.Server.Host)
	assert.Equal(t, "8080", cfg.Server.Port)
	assert.Equal(t, "db.example.com", cfg.Database.Host)
	assert.Equal(t, "5433", cfg.Database.Port)
	assert.Equal(t, "mydb", cfg.Database.DBName)
	assert.Equal(t, 48*time.Hour, cfg.Auth.TokenDuration)
}

func TestDatabaseConfigGetDSN(t *testing.T) {
	dbConfig := DatabaseConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "secret",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	dsn := dbConfig.GetDSN()
	expected := "host=localhost port=5432 user=postgres password=secret dbname=testdb sslmode=disable"
	assert.Equal(t, expected, dsn)
}

func TestServerConfigGetAddress(t *testing.T) {
	serverConfig := ServerConfig{
		Host: "0.0.0.0",
		Port: "50051",
	}

	address := serverConfig.GetAddress()
	assert.Equal(t, "0.0.0.0:50051", address)
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "uses default when not set",
			key:          "TEST_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
		{
			name:         "uses env value when set",
			key:          "TEST_VAR",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetDurationEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue time.Duration
		envValue     string
		expected     time.Duration
	}{
		{
			name:         "uses default when not set",
			key:          "TEST_DURATION",
			defaultValue: 1 * time.Hour,
			envValue:     "",
			expected:     1 * time.Hour,
		},
		{
			name:         "parses valid duration",
			key:          "TEST_DURATION",
			defaultValue: 1 * time.Hour,
			envValue:     "30m",
			expected:     30 * time.Minute,
		},
		{
			name:         "uses default for invalid duration",
			key:          "TEST_DURATION",
			defaultValue: 1 * time.Hour,
			envValue:     "invalid",
			expected:     1 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getDurationEnv(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}
