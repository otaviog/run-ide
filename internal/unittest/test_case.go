// Package unittest holds what every unit test library integration has in
// common. A library's own package, such as catch2, discovers the test cases;
// the test picker shows them without knowing where they came from.
package unittest

import "slices"

// TestCase is one test case of a test binary.
type TestCase struct {
	Name string
	Tags []string // Empty when the library has no tags, or the test has none.
}

// HasTags reports whether any of cases is tagged. Libraries without tags never
// have one.
func HasTags(cases []TestCase) bool {
	return slices.ContainsFunc(cases, func(testCase TestCase) bool {
		return len(testCase.Tags) > 0
	})
}
