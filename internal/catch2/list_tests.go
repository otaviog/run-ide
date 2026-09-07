// Package catch2 discovers the test cases inside a Catch2 test binary.
package catch2

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// TestCase is one Catch2 test case as reported by --list-tests.
type TestCase struct {
	Name string
	Tags []string
}

// ListTests runs the Catch2 binary at path with --list-tests and returns the
// test cases it reports.
func ListTests(path string) ([]TestCase, error) {
	cmd := exec.Command(path, "--list-tests", "--verbosity", "high")

	output, err := cmd.Output()
	if err != nil {
		// errors.As unwraps until it finds an *exec.ExitError, which is the
		// only error type carrying the child's stderr.
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("list tests of %s: %w: %s", path, err, exitErr.Stderr)
		}
		return nil, fmt.Errorf("list tests of %s: %w", path, err)
	}

	return ParseTestList(string(output))
}

// ParseTestList turns the --list-tests output into test cases.
//
// EXERCISE 3 — string handling, slices, and nil vs empty (see EXERCISES.md).
// Catch2 prints:
//
//	All available test cases:
//	  vector capacity grows
//	      [vector][growth]
//	  plain test with no tags
//	2 matching test cases
//
// Test names are indented two spaces; a tag line is indented further and holds
// bracketed tags. The first and last lines are headers, not tests.
//
// Useful pieces: strings.Lines (Go 1.24+) or strings.Split, strings.TrimSpace,
// strings.HasPrefix, strings.Cut and strings.FieldsFunc.
// Run: go test ./internal/catch2/
func ParseTestList(output string) ([]TestCase, error) {
	lines := strings.Lines(output)

	cases := []TestCase{}
	for line := range lines {
		if !strings.HasPrefix(line, " ") {
			continue
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			tags := strings.FieldsFunc(line, func(char rune) bool {
				return char == '[' || char == ']'
			})
			if len(cases) > 0 {
				cases[len(cases)-1].Tags = append(cases[len(cases)-1].Tags, tags...)
			} else {
				return nil, fmt.Errorf("unexpected tag line %q with no preceding test case", line)
			}
		} else {
			cases = append(cases, TestCase{Name: line})
		}
	}

	return cases, nil
}
