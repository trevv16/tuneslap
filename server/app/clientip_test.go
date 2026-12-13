package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// app.Test connects from 0.0.0.0, which stands in for the reverse proxy
func rateLimitedApp(t *testing.T, trustedProxies string) func(forwardedFor ...string) int {
	t.Helper()
	t.Setenv("TRUSTED_PROXIES", trustedProxies)
	app := fiber.New()
	attachMiddleware(app)
	app.Get("/ping", func(c *fiber.Ctx) error { return c.SendString("pong") })

	return func(forwardedFor ...string) int {
		req := httptest.NewRequest("GET", "/ping", nil)
		for _, value := range forwardedFor {
			req.Header.Add("X-Forwarded-For", value)
		}
		resp, err := app.Test(req)
		require.NoError(t, err)
		return resp.StatusCode
	}
}

func exhaust(t *testing.T, get func(...string) int, forwardedFor ...string) {
	t.Helper()
	for i := 0; i < 30; i++ {
		require.Equal(t, http.StatusOK, get(forwardedFor...))
	}
	require.Equal(t, http.StatusTooManyRequests, get(forwardedFor...))
}

func TestRateLimitPerClientBehindTrustedProxy(t *testing.T) {
	get := rateLimitedApp(t, "0.0.0.0, 10.0.0.0/8")
	exhaust(t, get, "203.0.113.1")

	assert.Equal(t, http.StatusOK, get("203.0.113.2"), "another client has its own limit")
	assert.Equal(t, http.StatusOK, get("203.0.113.3, 10.1.2.3"), "trusted hops are skipped")
	// Entries the client prepends, or sends as an earlier header, are ignored
	assert.Equal(t, http.StatusTooManyRequests, get("198.51.100.9, 203.0.113.1"))
	assert.Equal(t, http.StatusTooManyRequests, get("198.51.100.9", "203.0.113.1"))
}

func TestRateLimitIgnoresForwardedForFromUntrustedPeer(t *testing.T) {
	get := rateLimitedApp(t, "")
	exhaust(t, get, "203.0.113.1")

	assert.Equal(t, http.StatusTooManyRequests, get("203.0.113.2"))
}

func TestRateLimitRelaxedOnlyInE2ETestMode(t *testing.T) {
	t.Setenv("E2E_TEST_MODE", "true")
	get := rateLimitedApp(t, "")
	for i := 0; i < 100; i++ {
		require.Equal(t, http.StatusOK, get())
	}

	for _, value := range []string{"", "false", "1"} {
		t.Setenv("E2E_TEST_MODE", value)
		exhaust(t, rateLimitedApp(t, ""))
	}
}
