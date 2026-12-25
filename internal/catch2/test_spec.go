package catch2

import "strings"

// TestSpec builds the single argument that selects the tests called names. They
// have to share one argument, separated by commas: Catch2 reads separate
// arguments as one filter that has to match all of them, which runs nothing.
func TestSpec(names []string) string {
	escaped := make([]string, 0, len(names))
	for _, name := range names {
		escaped = append(escaped, escapeName(name))
	}
	return strings.Join(escaped, ",")
}

var specEscaper = strings.NewReplacer(`\`, `\\`, `,`, `\,`, `[`, `\[`, `"`, `\"`)

// escapeName protects the characters Catch2 gives a meaning to. A leading `~`
// would exclude the test, and a leading `-` would be read as an option.
func escapeName(name string) string {
	escaped := specEscaper.Replace(name)
	if strings.HasPrefix(name, "~") || strings.HasPrefix(name, "-") {
		return `\` + escaped
	}
	return escaped
}
