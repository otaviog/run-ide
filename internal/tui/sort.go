package tui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/otaviog/run-ide/internal/unittest"
)

// sortedNames returns a copy of names in alphabetic order, ignoring case.
func sortedNames(names []string) []string {
	sorted := slices.Clone(names)
	slices.SortStableFunc(sorted, compareFold)
	return sorted
}

// sortedCases returns a copy of cases in the order to show them: by tag when
// the test library provides tags, by name otherwise.
func sortedCases(cases []unittest.TestCase) []unittest.TestCase {
	compare := compareByName
	if unittest.HasTags(cases) {
		compare = compareByTag
	}

	sorted := slices.Clone(cases)
	slices.SortStableFunc(sorted, compare)
	return sorted
}

// compareByTag orders by tags, then by name. Untagged cases come last.
func compareByTag(a, b unittest.TestCase) int {
	aTagged, bTagged := len(a.Tags) > 0, len(b.Tags) > 0
	if aTagged != bTagged {
		if aTagged {
			return -1
		}
		return 1
	}
	return cmp.Or(slices.CompareFunc(a.Tags, b.Tags, compareFold), compareByName(a, b))
}

func compareByName(a, b unittest.TestCase) int {
	return compareFold(a.Name, b.Name)
}

// compareFold compares alphabetically, ignoring case.
func compareFold(a, b string) int {
	return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
}
