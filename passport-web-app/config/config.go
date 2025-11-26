package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds the application configuration
type Config struct {
	Port         string
	DatabaseURL  string
	Environment  string
	JWTSecret    string
	AppName      string
	AppLogo      string
	AppColor     string
	MaxFileSize  int64
	UploadPath   string
	DateFormat   string
	CustomFields map[string]string
	Module       string // for customization (passport, visa, etc.)
}

// LoadConfig loads the application configuration
func LoadConfig() (*Config, error) {
	port := getEnv("PORT", "8080")
	dbURL := getEnv("DATABASE_URL", "postgresql://user:password@localhost/passport_db?sslmode=disable")
	environment := getEnv("ENVIRONMENT", "development")
	jwtSecret := getEnv("JWT_SECRET", "default_secret_key_change_in_production")
	appName := getEnv("APP_NAME", "Professional Management System")
	appLogo := getEnv("APP_LOGO", "/static/images/logo.png")
	appColor := getEnv("APP_COLOR", "#007bff")
	maxFileSizeStr := getEnv("MAX_FILE_SIZE", "10485760") // 10MB default
	uploadPath := getEnv("UPLOAD_PATH", "./uploads")
	dateFormat := getEnv("DATE_FORMAT", "2006-01-02")
	customFieldsStr := getEnv("CUSTOM_FIELDS", "")
	module := getEnv("MODULE", "passport") // Allows customization for different modules (passport, visa, etc.)

	return &Config{
		Port:         port,
		DatabaseURL:  dbURL,
		Environment:  environment,
		JWTSecret:    jwtSecret,
		AppName:      appName,
		AppLogo:      appLogo,
		AppColor:     appColor,
		MaxFileSize:  parseInt64(maxFileSizeStr, 10485760),
		UploadPath:   uploadPath,
		DateFormat:   dateFormat,
		CustomFields: parseCustomFields(customFieldsStr),
		Module:       module,
	}, nil
}

// getEnv retrieves environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// parseInt64 converts a string to int64 with fallback
func parseInt64(s string, defaultValue int64) int64 {
	var result int64
	_, err := fmt.Sscanf(s, "%d", &result)
	if err != nil {
		return defaultValue
	}
	return result
}

// parseCustomFields parses custom fields from environment variable in key=value format
func parseCustomFields(s string) map[string]string {
	if s == "" {
		return make(map[string]string)
	}

	result := make(map[string]string)
	pairs := strings.Split(s, ",")

	for _, pair := range pairs {
		kv := strings.Split(pair, "=")
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])
			result[key] = value
		}
	}

	return result
}