package node

import (
	"strings"
	"testing"

	"gotest.tools/v3/assert"
)

func TestErrorCodeScanner(t *testing.T) {
	tests := []struct {
		name   string
		writes []string
		want   string
	}{
		{
			name: "npm 10 EUSAGE, before its usage text",
			writes: []string{"npm error code EUSAGE\nnpm error\nnpm error `npm ci` can only install packages when your package.json and package-lock.json are in sync.\n" +
				"npm error\nnpm error Clean install a project\nnpm error\nnpm error Usage:\nnpm error npm ci\n"},
			want: "EUSAGE",
		},
		{
			name:   "npm before 10",
			writes: []string{"npm ERR! code ERESOLVE\nnpm ERR! ERESOLVE unable to resolve dependency tree\n"},
			want:   "ERESOLVE",
		},
		{
			name:   "npm code with digits and underscores",
			writes: []string{"npm error code E404\n", "npm error code ERR_SOCKET_TIMEOUT\n"},
			want:   "ERR_SOCKET_TIMEOUT",
		},
		{
			name:   "npm lifecycle script exit status is not a code",
			writes: []string{"npm error code 1\nnpm error path /app/node_modules/foo\nnpm error command failed\n"},
			want:   "",
		},
		{
			name:   "npm code mentioned mid-line is not npm's code line",
			writes: []string{"> echo npm error code EFAKE\n"},
			want:   "",
		},
		{
			name:   "coloured npm output",
			writes: []string{"\x1b[31mnpm\x1b[39m \x1b[41merror\x1b[49m code EUSAGE\x1b[0m\r\n"},
			want:   "EUSAGE",
		},
		{
			name:   "code line split across writes",
			writes: []string{"npm err", "or code EUS", "AGE\nnpm error\n"},
			want:   "EUSAGE",
		},
		{
			name:   "last line without a newline",
			writes: []string{"npm error\nnpm error code EUSAGE"},
			want:   "EUSAGE",
		},
		{
			name:   "pnpm 12",
			writes: []string{"Error: ERR_PNPM_OUTDATED_LOCKFILE\n\n  × installing dependencies\n"},
			want:   "ERR_PNPM_OUTDATED_LOCKFILE",
		},
		{
			name:   "older pnpm",
			writes: []string{" ERR_PNPM_OUTDATED_LOCKFILE  Cannot install with \"frozen-lockfile\" because pnpm-lock.yaml is not up to date with package.json\n"},
			want:   "ERR_PNPM_OUTDATED_LOCKFILE",
		},
		{
			name:   "last code wins",
			writes: []string{" WARN  GET https://registry.npmjs.org/foo error (ERR_PNPM_FETCH_FAILED). Will retry.\n ERR_PNPM_NO_MATCHING_VERSION  No matching version found\n"},
			want:   "ERR_PNPM_NO_MATCHING_VERSION",
		},
		{
			name:   "yarn names no code",
			writes: []string{"error Your lockfile needs to be updated, but yarn was run with `--frozen-lockfile`.\n"},
			want:   "",
		},
		{
			name:   "code after an overlong line",
			writes: []string{strings.Repeat("=", 3*maxScannedLine), "\nnpm error code EUSAGE\n"},
			want:   "EUSAGE",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s errorCodeScanner
			for _, w := range tc.writes {
				n, err := s.Write([]byte(w))
				assert.NilError(t, err)
				assert.Equal(t, n, len(w))
			}
			assert.Equal(t, s.Code(), tc.want)
		})
	}
}

func TestErrorCodeScanner_HoldsAtMostOneCappedLine(t *testing.T) {
	var s errorCodeScanner
	for range 10 {
		_, _ = s.Write([]byte(strings.Repeat("x", maxScannedLine)))
	}
	assert.Equal(t, len(s.line), maxScannedLine)
}
