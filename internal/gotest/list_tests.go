// Package gotest discovers the tests inside a compiled Go test binary and
// builds the pattern that selects some of them.
package gotest

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/otaviog/run-ide/internal/unittest"
)

// ListTests runs the test binary at path, in the given directory and
// environment, and returns the tests, examples and fuzz targets it reports.
// Benchmarks are left out because -run does not select them. filter is a regular
// expression matched against the names; when empty, every test is listed.
func ListTests(path, filter, cwd string, env []string) ([]unittest.TestCase, error) {
	if filter == "" {
		// An empty -test.list means not listing at all: it would run the tests.
		filter = "."
	}
	cmd := exec.Command(path, "-test.list", filter)
	cmd.Dir = cwd
	cmd.Env = env

	output, err := cmd.Output()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return nil, fmt.Errorf("list tests: %w: %s", err, exitErr.Stderr)
	}
	if err != nil {
		return nil, fmt.Errorf("list tests: %w", err)
	}
	return parseTestList(string(output)), nil
}

// parseTestList reads one name per line. Lines that are not a test name are
// skipped: benchmarks are listed too, and a TestMain or an init function may
// print to stdout as well.
func parseTestList(output string) []unittest.TestCase {
	cases := []unittest.TestCase{}
	for line := range strings.Lines(output) {
		if name := strings.TrimRight(line, "\r\n"); isTestName(name) {
			cases = append(cases, unittest.TestCase{Name: name})
		}
	}
	return cases
}

var namePrefixes = []string{"Test", "Example", "Fuzz"}

// isTestName follows the rule of `go test`: a known prefix, then nothing or an
// identifier that does not continue in lower case, so Testing is not a test.
func isTestName(name string) bool {
	for _, prefix := range namePrefixes {
		rest, found := strings.CutPrefix(name, prefix)
		if !found {
			continue
		}
		first, _ := utf8.DecodeRuneInString(rest)
		return !unicode.IsLower(first) && !strings.ContainsFunc(rest, isNotIdentifierRune)
	}
	return false
}

func isNotIdentifierRune(char rune) bool {
	return char != '_' && !unicode.IsLetter(char) && !unicode.IsDigit(char)
}
