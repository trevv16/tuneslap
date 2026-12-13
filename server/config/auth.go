package config

import (
	"os"
	"strings"
)

// IsAuthEnabled reports whether signup, signin and password reset are available.
// Enabled unless AUTH_ENABLED is "false" or "0".
func IsAuthEnabled() bool {
	value := os.Getenv("AUTH_ENABLED")
	return !strings.EqualFold(value, "false") && value != "0"
}
