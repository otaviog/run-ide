package projectfile

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/otaviog/run-ide/internal/program"
)

// writeFile writes content at dir/name and returns the full path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("Expected no error creating fixture dir, but got: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("Expected no error writing fixture, but got: %v", err)
	}
	return path
}

// programNames lists the names of the merged programs, in order.
func programNames(programs []program.Program) []string {
	names := make([]string, 0, len(programs))
	for _, p := range programs {
		names = append(names, p.Name)
	}
	return names
}

// TestResolveIncludesMergesNested checks that includes are followed
// depth-first, that a nested include is resolved relative to its own file, and
// that included programs come before the including file's own programs.
func TestResolveIncludesMergesNested(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "sub/deep.yml", `
programs:
  - name: deep
    program: /usr/bin/deep
`)
	writeFile(t, dir, "sub/mid.yml", `
include:
  - deep.yml
programs:
  - name: mid
    program: /usr/bin/mid
`)
	rootPath := writeFile(t, dir, "root.yml", `
include:
  - sub/mid.yml
programs:
  - name: root
    program: /usr/bin/root
`)

	root, err := LoadYaml(rootPath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	merged, err := ResolveIncludes(*root, rootPath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	want := []string{"deep", "mid", "root"}
	if got := programNames(merged.Programs); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected programs to be %v, but got: %v", want, got)
	}
	if len(merged.Include) != 0 {
		t.Errorf("Expected the merged include list to be empty, but got: %v", merged.Include)
	}
}

// TestResolveIncludesIncluderOverridesArguments checks that an argument
// declared by the including file wins over the same name in an included one.
func TestResolveIncludesIncluderOverridesArguments(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "base.yml", `
arguments:
  config:
    default: [from-base]
  only-base:
    default: [kept]
`)
	rootPath := writeFile(t, dir, "root.yml", `
include:
  - base.yml
arguments:
  config:
    default: [from-root]
`)

	root, err := LoadYaml(rootPath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	merged, err := ResolveIncludes(*root, rootPath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	want := map[string]program.Argument{
		"config":    {DefaultValues: []string{"from-root"}},
		"only-base": {DefaultValues: []string{"kept"}},
	}
	if !reflect.DeepEqual(merged.Arguments, want) {
		t.Errorf("Expected arguments to be %v, but got: %v", want, merged.Arguments)
	}
}

// TestResolveIncludesCycleTerminates checks that a file including itself back
// through the chain is skipped instead of looping forever or erroring.
func TestResolveIncludesCycleTerminates(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "other.yml", `
include:
  - root.yml
programs:
  - name: other
    program: /usr/bin/other
`)
	rootPath := writeFile(t, dir, "root.yml", `
include:
  - other.yml
programs:
  - name: root
    program: /usr/bin/root
`)

	root, err := LoadYaml(rootPath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	merged, err := ResolveIncludes(*root, rootPath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	want := []string{"other", "root"}
	if got := programNames(merged.Programs); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected programs to be %v, but got: %v", want, got)
	}
}

// TestResolveIncludesMissingFile checks that an include pointing at a file
// that does not exist is reported.
func TestResolveIncludesMissingFile(t *testing.T) {
	dir := t.TempDir()
	rootPath := writeFile(t, dir, "root.yml", `
include:
  - does-not-exist.yml
`)

	root, err := LoadYaml(rootPath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	merged, err := ResolveIncludes(*root, rootPath)
	if err == nil {
		t.Fatalf("Expected an error for a missing include, but got unit: %+v", merged)
	}
	if !os.IsNotExist(err) {
		t.Errorf("Expected a not-exist error, but got: %v", err)
	}
	if merged != nil {
		t.Errorf("Expected a nil unit on error, but got: %+v", merged)
	}
}
