package node

import (
	"bytes"
	"regexp"
	"strings"
)

// maxScannedLine caps how much of one line errorCodeScanner holds, so a
// package manager printing a long line without a newline, a progress bar or
// a minified stack trace, can't grow it without bound. Error codes come at the
// start of a line, well inside it.
const maxScannedLine = 4096

var (
	ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

	// npmErrorCode matches the line npm names its failure on: "npm error code
	// EUSAGE", or "npm ERR! code EUSAGE" before npm 10. Codes start with E; a
	// lifecycle script's failure prints its exit status there instead, as
	// "code 1", which says nothing the exit status doesn't.
	npmErrorCode = regexp.MustCompile(`^npm (?:error|ERR!) code (E[A-Z0-9_]+)$`)

	// pnpmErrorCode matches pnpm's codes wherever they are in a line: older
	// pnpm prints " ERR_PNPM_OUTDATED_LOCKFILE  Cannot install..." on stdout,
	// pnpm 12 "Error: ERR_PNPM_OUTDATED_LOCKFILE" on stderr.
	pnpmErrorCode = regexp.MustCompile(`\b(ERR_PNPM_[A-Z0-9_]+)`)
)

// errorCodeScanner watches a package manager's output as it is forwarded for
// the code the package manager names its failure with, so that setup-node's
// own last line can name it too. The package manager prints the code before
// whatever it prints next, which for npm's EUSAGE is its whole usage text, so
// by the end of the output it has scrolled out of view. Yarn and bun print no
// codes; their last line already says what went wrong.
type errorCodeScanner struct {
	line []byte
	code string
}

// Write scans each complete line in p, holding any partial one until the rest
// arrives. It never fails, so it can't stop the output it watches from being
// forwarded.
func (s *errorCodeScanner) Write(p []byte) (int, error) {
	n := len(p)
	for {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			s.hold(p)
			return n, nil
		}
		s.hold(p[:i])
		s.scanLine()
		p = p[i+1:]
	}
}

// Code returns the last error code seen, after scanning any final line that
// had no newline. It is empty if the output named none.
func (s *errorCodeScanner) Code() string {
	if len(s.line) > 0 {
		s.scanLine()
	}
	return s.code
}

func (s *errorCodeScanner) hold(p []byte) {
	room := maxScannedLine - len(s.line)
	s.line = append(s.line, p[:min(len(p), max(room, 0))]...)
}

func (s *errorCodeScanner) scanLine() {
	line := strings.TrimSpace(ansiEscape.ReplaceAllString(string(s.line), ""))
	s.line = s.line[:0]
	if m := npmErrorCode.FindStringSubmatch(line); m != nil {
		s.code = m[1]
	} else if m := pnpmErrorCode.FindStringSubmatch(line); m != nil {
		s.code = m[1]
	}
}
