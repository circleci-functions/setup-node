package clitest_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/skip"
)

// TestCLI_UnknownFlag verifies an unrecognised flag is a non-zero exit rather
// than being silently ignored.
func TestCLI_UnknownFlag(t *testing.T) {
	_, run := sandbox(t)
	_, err := run(t, nil, "--no-such-flag")
	assert.Assert(t, err != nil, "expected non-zero exit for unknown flag")
}

// TestCLI_InstallPackages_InvalidPackageManager verifies that a --package-manager
// outside the known set is rejected at flag parsing, before anything runs.
func TestCLI_InstallPackages_InvalidPackageManager(t *testing.T) {
	_, run := sandbox(t)
	out, err := run(t, nil, "install-packages", "--package-manager", "not-a-real-pm")
	assert.Assert(t, err != nil, "expected non-zero exit; output: %s", out)
	assert.Assert(t, strings.Contains(out, "package-manager"),
		"expected the error to mention package-manager; got: %s", out)
}

// TestCLI_InstallPackages_AppDirDoesNotExist verifies that a missing --app-dir fails
// with an error naming the flag rather than proceeding.
func TestCLI_InstallPackages_AppDirDoesNotExist(t *testing.T) {
	_, run := sandbox(t)
	out, err := run(t, nil, "install-packages", "--app-dir", "/nonexistent-dir-xyz/app", "--package-manager", "npm")
	assert.Assert(t, err != nil, "expected non-zero exit; output: %s", out)
	assert.Assert(t, strings.Contains(out, "app-dir"),
		"expected the error to mention app-dir; got: %s", out)
}

// TestCLI_InstallPackages_PackageManagerNotOnPATH verifies that an explicitly named
// package manager missing from PATH is a clear error, with caching on or off.
// pnpm and yarn are asked for their cache directory when caching is on, so a
// check that ran only before the install would be preempted by that query's
// error. PATH is pointed at an empty dir so no package manager binary is found.
func TestCLI_InstallPackages_PackageManagerNotOnPATH(t *testing.T) {
	for _, pm := range []string{"npm", "yarn", "pnpm", "bun"} {
		for _, cache := range []string{"--cache=true", "--cache=false"} {
			t.Run(pm+" "+cache, func(t *testing.T) {
				_, run := sandbox(t)
				appDir := copyFixture(t, "npm")

				out, err := run(t, map[string]string{"PATH": t.TempDir()},
					"install-packages", "--app-dir", appDir, "--package-manager", pm, cache)
				assert.Assert(t, err != nil, "expected non-zero exit; output: %s", out)
				assert.Assert(t, strings.Contains(out, pm+" binary not found on PATH"),
					"expected the error to mention the binary was not found; got: %s", out)
			})
		}
	}
}

// TestCLI_InstallPackages_DefaultNpmCommand verifies that npm's default install
// is a clean install that skips npm's audit and funding checks, which a CI
// install has no use for.
func TestCLI_InstallPackages_DefaultNpmCommand(t *testing.T) {
	_, run := sandbox(t)
	appDir := copyFixture(t, "npm")

	argsFile := filepath.Join(t.TempDir(), "args")
	stub := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > '" + argsFile + "'\n"
	//nolint:gosec // test stub with fixed content; 0700 so it is executable
	assert.NilError(t, os.WriteFile(filepath.Join(stub, "npm"), []byte(script), 0700))

	out, err := run(t, map[string]string{"PATH": stub + string(os.PathListSeparator) + os.Getenv("PATH")},
		"install-packages", "--app-dir", appDir, "--cache=false")
	assert.NilError(t, err, "output: %s", out)

	got, err := os.ReadFile(argsFile) //nolint:gosec // a path this test chose
	assert.NilError(t, err, "npm was not run; output: %s", out)
	assert.Equal(t, strings.TrimSpace(string(got)), "ci --no-audit --no-fund")
}

// TestCLI_InstallPackages_FailureNamesCommand verifies that when the install
// fails, setup-node's last line names the command that ran and the package
// manager's error code. npm prints its code before its whole usage text, so
// without this the last line a reader sees says nothing about why.
func TestCLI_InstallPackages_FailureNamesCommand(t *testing.T) {
	skip.If(t, runtime.GOOS == "windows", "the package manager stubs are shell scripts")

	const npmEUSAGE = "#!/bin/sh\n" +
		"echo 'npm error code EUSAGE' >&2\n" +
		"echo 'npm error `npm ci` can only install packages when your package.json and package-lock.json are in sync.' >&2\n" +
		"echo 'npm error Missing: left-pad@1.3.0 from lock file' >&2\n" +
		"echo 'npm error Clean install a project' >&2\n" +
		"echo 'npm error Run \"npm help ci\" for more info' >&2\n" +
		"exit 1\n"
	tests := []struct {
		name      string
		pm        string
		script    string
		args      []string
		wantCause string
		wantLast  string
	}{
		{
			name:      "npm ci, out-of-sync lockfile",
			pm:        "npm",
			script:    npmEUSAGE,
			wantCause: "npm error Missing: left-pad@1.3.0 from lock file",
			wantLast:  "npm ci --no-audit --no-fund: EUSAGE: exit status 1",
		},
		{
			name:      "override command",
			pm:        "npm",
			script:    "#!/bin/sh\necho 'npm error code ERESOLVE' >&2\necho 'npm error ERESOLVE unable to resolve dependency tree' >&2\nexit 1\n",
			args:      []string{"--override-command", "npm install --no-audit"},
			wantCause: "npm error ERESOLVE unable to resolve dependency tree",
			wantLast:  "npm install --no-audit: ERESOLVE: exit status 1",
		},
		{
			name:      "pnpm, code on stdout",
			pm:        "pnpm",
			script:    "#!/bin/sh\necho ' ERR_PNPM_OUTDATED_LOCKFILE  Cannot install with \"frozen-lockfile\"'\nexit 1\n",
			args:      []string{"--package-manager", "pnpm"},
			wantCause: "Cannot install with \"frozen-lockfile\"",
			wantLast:  "pnpm install --frozen-lockfile: ERR_PNPM_OUTDATED_LOCKFILE: exit status 1",
		},
		{
			name:      "no code printed",
			pm:        "yarn",
			script:    "#!/bin/sh\necho 'error Your lockfile needs to be updated' >&2\nexit 2\n",
			args:      []string{"--package-manager", "yarn"},
			wantCause: "error Your lockfile needs to be updated",
			wantLast:  "yarn install --frozen-lockfile: exit status 2",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, run := sandbox(t)
			appDir := copyFixture(t, "npm")

			args := append([]string{"install-packages", "--app-dir", appDir, "--cache=false"}, tc.args...)
			out, err := run(t, map[string]string{"PATH": stubPATH(t, map[string]string{tc.pm: tc.script})}, args...)
			assert.Assert(t, err != nil, "expected non-zero exit; output: %s", out)

			assert.Assert(t, strings.Contains(out, tc.wantCause), "expected the package manager's output to be forwarded; got: %s", out)
			lines := strings.Split(strings.TrimSpace(out), "\n")
			assert.Equal(t, lines[len(lines)-1], tc.wantLast)
		})
	}
}

// TestCLI_InstallPackages_BackgroundProcessDoesNotHang verifies that an
// install which leaves a process running that holds its output open, as a
// postinstall script starting a daemon would, still finishes once the install
// itself exits.
func TestCLI_InstallPackages_BackgroundProcessDoesNotHang(t *testing.T) {
	skip.If(t, runtime.GOOS == "windows", "the npm stub is a shell script")
	_, run := sandbox(t)
	appDir := copyFixture(t, "npm")
	script := "#!/bin/sh\necho installed\nsleep 60 &\nexit 0\n"

	start := time.Now()
	out, err := run(t, map[string]string{"PATH": stubPATH(t, map[string]string{"npm": script})},
		"install-packages", "--app-dir", appDir, "--cache=false")
	assert.NilError(t, err, "output: %s", out)
	assert.Assert(t, strings.Contains(out, "installed"), "output: %s", out)
	assert.Assert(t, time.Since(start) < 30*time.Second, "install waited on its background process; took %s", time.Since(start))
}
