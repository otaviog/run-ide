package gotest

import "strings"

// RunPattern builds the -run pattern that selects exactly the tests called
// names, with all of their subtests. Names are Go identifiers, so they need no
// escaping.
func RunPattern(names []string) string {
	return "^(" + strings.Join(names, "|") + ")$"
}
