package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthRoutesFollowAuthEnabled(t *testing.T) {
	routes := []string{"signup", "signin", "forgot", "reset"}

	// An empty body fails validation with 400 before any database access,
	// so 400 means the request reached the handler and 403 means it was refused.
	cases := []struct {
		name   string
		value  string
		status int
	}{
		{"unset is enabled", "", http.StatusBadRequest},
		{"true", "true", http.StatusBadRequest},
		{"false", "false", http.StatusForbidden},
		{"FALSE", "FALSE", http.StatusForbidden},
		{"zero", "0", http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("AUTH_ENABLED", tc.value)
			app := fiber.New()
			SetupRoutes(app)

			for _, route := range routes {
				req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+route, strings.NewReader("{}"))
				req.Header.Set("Content-Type", "application/json")
				resp, err := app.Test(req)
				require.NoError(t, err)
				assert.Equal(t, tc.status, resp.StatusCode, route)
			}
		})
	}
}
