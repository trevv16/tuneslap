package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// LoadENV loads environment variables from .env file only in local development.
// In production, staging, or test environments, .env files are not loaded.
// Environment variables should be provided directly by the deployment platform.
func LoadENV() error {
	goEnv := os.Getenv("GO_ENV")
	// Only load .env file in local development (when GO_ENV is empty or "local")
	if goEnv == "" || goEnv == "local" {
		_ = godotenv.Load() // Ignore error if file doesn't exist
	}
	return nil
}

// ValidateRequiredConfig checks if critical environment variables are set
func ValidateRequiredConfig() error {
	required := []string{
		"PORT",
		"JWT_SECRET",
		"DATABASE",
		"MONGODB_URI",
		"REDIS_URL",
		"USER_UPLOADS_BUCKET",
		"MEDIA_BUCKET",
	}

	// Add storage-provider-specific requirements
	storageProvider := os.Getenv("STORAGE_PROVIDER")
	if storageProvider == "gcs" {
		required = append(required,
			"GOOGLE_SERVICE_ACCOUNT_EMAIL",
			"GOOGLE_PRIVATE_KEY_PATH",
		)
	} else {
		// S3 is the default provider
		required = append(required,
			"S3_ACCESS_KEY",
			"S3_SECRET_KEY",
		)
	}

	missing := []string{}
	for _, key := range required {
		if os.Getenv(key) == "" {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %v", missing)
	}

	// Processing deletes the original from the uploads bucket, which would
	// delete the processed file too if both names pointed at one bucket.
	if os.Getenv("MEDIA_BUCKET") == os.Getenv("USER_UPLOADS_BUCKET") {
		return fmt.Errorf("MEDIA_BUCKET and USER_UPLOADS_BUCKET must be different buckets")
	}

	return nil
}

// defaultCORSOrigins covers a local install: the app and the API explorer.
const defaultCORSOrigins = "http://localhost:3000,http://localhost:3001,http://localhost:8081"

// GetCORSAllowedOrigins returns the comma separated CORS_ALLOWED_ORIGINS.
// A bare "*" is ignored because the API sends credentials, which forbids it.
func GetCORSAllowedOrigins() string {
	var origins []string
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin != "" && origin != "*" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		return defaultCORSOrigins
	}
	return strings.Join(origins, ",")
}

// GetMaxStorageBytes returns the maximum storage limit in bytes from MAX_STORAGE_BYTES environment variable.
// Returns -1 if not set or invalid, indicating unlimited storage.
func GetMaxStorageBytes() int64 {
	value := os.Getenv("MAX_STORAGE_BYTES")
	if value == "" {
		return -1 // -1 indicates unlimited
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 0 {
		return -1 // Invalid value, default to unlimited
	}

	return parsed
}

// DefaultMaxUploadBytes is the per-file upload limit when MAX_UPLOAD_BYTES is unset
const DefaultMaxUploadBytes int64 = 100 * 1024 * 1024 // 100MB

// GetMaxUploadBytes returns the per-file upload limit from MAX_UPLOAD_BYTES.
// Unset or invalid values fall back to DefaultMaxUploadBytes.
func GetMaxUploadBytes() int64 {
	parsed, err := strconv.ParseInt(os.Getenv("MAX_UPLOAD_BYTES"), 10, 64)
	if err != nil || parsed <= 0 {
		return DefaultMaxUploadBytes
	}
	return parsed
}

// Demo mode constants
const (
	DemoMaxFileSize   int64 = 10 * 1024 * 1024 // 10MB
	DemoMaxMediaCount int   = 5
)

// IsDemoMode returns true if the application is running in demo mode
func IsDemoMode() bool {
	return os.Getenv("DEMO_MODE") == "true"
}
