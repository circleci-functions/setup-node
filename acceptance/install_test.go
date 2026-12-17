//go:build acceptance

package setupnode_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
)

// TestAcceptance_InstallPackages runs a real frozen install for each package manager
// against the registry and checks the packages landed. Whether a later step
// reaches the cache is TestAcceptance_CacheDirReuse's job.
func TestAcceptance_InstallPackages(t *testing.T) {
	for _, pm := range []string{"npm", "yarn", "pnpm", "bun"} {
		t.Run(pm, func(t *testing.T) {
			requirePM(t, pm)
			_, run := sandbox(t)
			appDir := copyFixture(t, pm)

			out, err := run(t, nil, "install-packages", "--app-dir", appDir, "--package-manager", pm)
			assert.NilError(t, err, "output: %s", out)

			_, statErr := os.Stat(filepath.Join(appDir, "node_modules", "is-odd"))
			assert.NilError(t, statErr, "expected node_modules/is-odd after install")
		})
	}
}

// TestAcceptance_InstallPackages_AutoDetectsFromLockfile verifies the package manager
// is picked from the lockfile when --package-manager is omitted.
func TestAcceptance_InstallPackages_AutoDetectsFromLockfile(t *testing.T) {
	requirePM(t, "npm")
	_, run := sandbox(t)
	appDir := copyFixture(t, "npm")

	out, err := run(t, nil, "install-packages", "--app-dir", appDir)
	assert.NilError(t, err, "output: %s", out)
	assert.Assert(t, strings.Contains(out, "using package manager npm"),
		"expected npm to be auto-detected; got: %s", out)
}

// TestAcceptance_InstallPackages_ExplicitOverridesAutoDetection verifies an explicit
// --package-manager wins over what the lockfiles would auto-detect. A yarn.lock
// is added alongside the npm fixture so auto-detection would pick yarn.
func TestAcceptance_InstallPackages_ExplicitOverridesAutoDetection(t *testing.T) {
	requirePM(t, "npm")
	_, run := sandbox(t)
	appDir := copyFixture(t, "npm")
	// #nosec G306: fixture file, not a secret
	assert.NilError(t, os.WriteFile(filepath.Join(appDir, "yarn.lock"), []byte(""), 0600))

	out, err := run(t, nil, "install-packages", "--app-dir", appDir, "--package-manager", "npm")
	assert.NilError(t, err, "output: %s", out)
	assert.Assert(t, strings.Contains(out, "using package manager npm"),
		"expected the explicit --package-manager npm to win; got: %s", out)
}

// TestAcceptance_InstallPackages_OutOfSyncLockfile verifies that when npm
// refuses a lockfile that doesn't match package.json, setup-node's last line
// names the command that ran and npm's error code, not just an exit status
// under npm's usage text.
func TestAcceptance_InstallPackages_OutOfSyncLockfile(t *testing.T) {
	requirePM(t, "npm")
	_, run := sandbox(t)
	appDir := copyFixture(t, "npm")
	// #nosec G306: fixture file, not a secret
	assert.NilError(t, os.WriteFile(filepath.Join(appDir, "package.json"),
		[]byte(`{"dependencies":{"is-odd":"^3.0.1","left-pad":"1.3.0"}}`), 0600))

	out, err := run(t, nil, "install-packages", "--app-dir", appDir, "--cache=false")
	assert.Assert(t, err != nil, "expected npm ci to fail; output: %s", out)
	assert.Assert(t, strings.Contains(out, "left-pad"), "expected npm's cause to be forwarded; got: %s", out)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	assert.Equal(t, lines[len(lines)-1], "npm ci --no-audit --no-fund: EUSAGE: exit status 1")
}
