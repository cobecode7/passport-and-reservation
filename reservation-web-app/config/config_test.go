package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	// Test with default values (no env vars)
	cfg, err := LoadConfig()
	assert.NoError(t, err)
	assert.Equal(t, "8080", cfg.Port)
	assert.Equal(t, "sqlite3://reservations.db", cfg.DatabaseURL)
	assert.Equal(t, "development", cfg.Environment)
	assert.Equal(t, "your-super-secret-jwt-key-change-in-production", cfg.JWTSecret)
	assert.Equal(t, "Professional Reservation System", cfg.AppName)
	assert.Equal(t, "/static/images/logo.png", cfg.AppLogo)
	assert.Equal(t, "#28a745", cfg.AppColor)
	assert.Equal(t, int64(10485760), cfg.MaxFileSize)
	assert.Equal(t, "./uploads", cfg.UploadPath)
	assert.Equal(t, "2006-01-02", cfg.DateFormat)
	assert.Equal(t, "reservation", cfg.Module)
	assert.Equal(t, 0, len(cfg.CustomFields))
}

func TestLoadConfigWithEnvVars(t *testing.T) {
	// Set up environment variables
	os.Setenv("PORT", "9090")
	defer os.Unsetenv("PORT")

	os.Setenv("DATABASE_URL", "postgresql://user:pass@localhost/testdb")
	defer os.Unsetenv("DATABASE_URL")

	os.Setenv("ENVIRONMENT", "production")
	defer os.Unsetenv("ENVIRONMENT")

	os.Setenv("JWT_SECRET", "test-secret")
	defer os.Unsetenv("JWT_SECRET")

	os.Setenv("APP_NAME", "Test App")
	defer os.Unsetenv("APP_NAME")

	os.Setenv("MAX_FILE_SIZE", "20971520") // 20MB
	defer os.Unsetenv("MAX_FILE_SIZE")

	os.Setenv("MODULE", "booking")
	defer os.Unsetenv("MODULE")

	os.Setenv("CUSTOM_FIELDS", "field1=value1,field2=value2")
	defer os.Unsetenv("CUSTOM_FIELDS")

	// Load config with environment variables
	cfg, err := LoadConfig()
	assert.NoError(t, err)
	assert.Equal(t, "9090", cfg.Port)
	assert.Equal(t, "postgresql://user:pass@localhost/testdb", cfg.DatabaseURL)
	assert.Equal(t, "production", cfg.Environment)
	assert.Equal(t, "test-secret", cfg.JWTSecret)
	assert.Equal(t, "Test App", cfg.AppName)
	assert.Equal(t, int64(20971520), cfg.MaxFileSize)
	assert.Equal(t, "booking", cfg.Module)
	assert.Equal(t, 2, len(cfg.CustomFields))
	assert.Equal(t, "value1", cfg.CustomFields["field1"])
	assert.Equal(t, "value2", cfg.CustomFields["field2"])
}

func TestGetEnv(t *testing.T) {
	// Test with environment variable not set
	result := getEnv("NON_EXISTENT_VAR", "default_value")
	assert.Equal(t, "default_value", result)

	// Test with environment variable set
	os.Setenv("TEST_VAR", "test_value")
	defer os.Unsetenv("TEST_VAR")

	result = getEnv("TEST_VAR", "default_value")
	assert.Equal(t, "test_value", result)
}

func TestParseInt64(t *testing.T) {
	// Test with valid string
	result := parseInt64("12345", 999)
	assert.Equal(t, int64(12345), result)

	// Test with invalid string (should return default)
	result = parseInt64("invalid", 999)
	assert.Equal(t, int64(999), result)

	// Test with empty string (should return default)
	result = parseInt64("", 999)
	assert.Equal(t, int64(999), result)
}

func TestParseCustomFields(t *testing.T) {
	// Test with empty string
	result := parseCustomFields("")
	assert.Equal(t, 0, len(result))

	// Test with valid custom fields
	result = parseCustomFields("field1=value1,field2=value2")
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "value1", result["field1"])
	assert.Equal(t, "value2", result["field2"])

	// Test with single field
	result = parseCustomFields("singlefield=singlevalue")
	assert.Equal(t, 1, len(result))
	assert.Equal(t, "singlevalue", result["singlefield"])
}