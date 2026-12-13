package app

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProductionImageDoesNotRunAsRoot(t *testing.T) {
	dockerfile, err := os.ReadFile("../Dockerfile")
	require.NoError(t, err)

	stages := strings.Split(string(dockerfile), "\nFROM ")
	users := regexp.MustCompile(`(?m)^USER\s+(\S+)`).FindAllStringSubmatch(stages[len(stages)-1], -1)

	require.NotEmpty(t, users, "final stage needs a USER instruction")
	assert.NotContains(t, []string{"root", "0"}, users[len(users)-1][1])
}

// Releases older than these have published security advisories
func TestModuleVersionFloors(t *testing.T) {
	goMod, err := os.ReadFile("../go.mod")
	require.NoError(t, err)

	for module, floor := range map[string][3]int{
		"github.com/gofiber/fiber/v2": {2, 52, 16},
		"golang.org/x/crypto":         {0, 61, 0},
	} {
		match := regexp.MustCompile(regexp.QuoteMeta(module) + ` v(\d+)\.(\d+)\.(\d+)`).FindStringSubmatch(string(goMod))
		require.NotNil(t, match, module)

		var version [3]int
		for i := range version {
			version[i], err = strconv.Atoi(match[i+1])
			require.NoError(t, err)
		}
		older := version[0] < floor[0] ||
			version[0] == floor[0] && (version[1] < floor[1] ||
				version[1] == floor[1] && version[2] < floor[2])
		assert.False(t, older, "%s %v is older than %v", module, version, floor)
	}
}
