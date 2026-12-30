// Package catch2 discovers the test cases inside a Catch2 test binary and
// builds the command line that selects some of them.
package catch2

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/otaviog/run-ide/internal/unittest"
)

// ListTests runs the Catch2 binary at path, in the given directory and
// environment, and returns the test cases it reports. filter is a Catch2 test
// spec, such as `[math]~[slow]`; when empty, every test is listed.
func ListTests(path, filter, cwd string, env []string) ([]unittest.TestCase, error) {
	// Catch2 v3 honors the xml reporter here; v2 ignores it and prints text.
	args := []string{"--list-tests", "--reporter", "xml"}
	if filter != "" {
		args = append(args, filter)
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = cwd
	cmd.Env = env

	output, runErr := cmd.Output()
	cases, parseErr := parseListOutput(output)

	// Catch2 v2 exits with the number of tests it listed, so a nonzero status
	// is only a failure when there is no list.
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) && len(cases) == 0 {
		return nil, fmt.Errorf("list tests of %s: %w: %s", path, runErr, exitErr.Stderr)
	}
	if runErr != nil && exitErr == nil {
		return nil, fmt.Errorf("list tests of %s: %w", path, runErr)
	}
	if parseErr != nil {
		return nil, fmt.Errorf("list tests of %s: %w", path, parseErr)
	}
	return cases, nil
}

// parseListOutput skips whatever the binary prints before the XML document, and
// falls back to the text format when there is none.
func parseListOutput(output []byte) ([]unittest.TestCase, error) {
	if start := bytes.Index(output, []byte("<?xml")); start >= 0 {
		return parseXMLTestList(output[start:])
	}
	return ParseTestList(string(output))
}

func parseXMLTestList(document []byte) ([]unittest.TestCase, error) {
	var list struct {
		TestCases []struct {
			Name string `xml:"Name"`
			Tags string `xml:"Tags"`
		} `xml:"TestCase"`
	}
	// Decode stops at the end of the root element, so output printed after the
	// document is harmless.
	if err := xml.NewDecoder(bytes.NewReader(document)).Decode(&list); err != nil {
		return nil, fmt.Errorf("parse xml test list: %w", err)
	}

	cases := make([]unittest.TestCase, 0, len(list.TestCases))
	for _, testCase := range list.TestCases {
		cases = append(cases, unittest.TestCase{Name: testCase.Name, Tags: splitTags(testCase.Tags)})
	}
	return cases, nil
}

const (
	nameIndent         = 2
	continuationIndent = 4
)

// ParseTestList parses the text format of Catch2 v2:
//
//	All available test cases:
//	  vector capacity grows
//	      [vector][growth]
//	  a name too long for one line continues
//	    on the next one
//	2 matching test cases
//
// Indentation is what tells a name, its continuation and its tags apart. Lines
// without any are headers.
func ParseTestList(output string) ([]unittest.TestCase, error) {
	cases := []unittest.TestCase{}
	for line := range strings.Lines(output) {
		text := strings.TrimSpace(line)
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if text == "" || indent < nameIndent {
			continue
		}
		if indent == nameIndent {
			cases = append(cases, unittest.TestCase{Name: text})
			continue
		}

		if len(cases) == 0 {
			return nil, fmt.Errorf("unexpected line %q with no preceding test case", text)
		}
		last := &cases[len(cases)-1]
		if indent == continuationIndent {
			last.Name += " " + text
		} else {
			last.Tags = append(last.Tags, splitTags(text)...)
		}
	}
	return cases, nil
}

func splitTags(tags string) []string {
	return strings.FieldsFunc(tags, func(char rune) bool {
		return char == '[' || char == ']'
	})
}
