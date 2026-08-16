package program

import (
	"reflect"
	"testing"
)

func findProgram(programs []Program, name string) (Program, bool) {
	for _, program := range programs {
		if program.Name == name {
			return program, true
		}
	}
	return Program{}, false
}

func TestResolve(t *testing.T) {
	sample_programs := []Program{
		{
			Inherit:   "",
			Name:      "base",
			Path:      "program1",
			Args:      []string{"ls", "-l"},
			Cwd:       "",
			EnvAppend: map[string]string{},
			Env:       map[string]string{},
			Definition: FileDefinition{
				Line: 1,
				File: "<file1>.json",
			},
		},
		{
			Inherit:   "base",
			Name:      "use1",
			Path:      "program1",
			Args:      []string{"ls", "-l"},
			Cwd:       "",
			EnvAppend: map[string]string{},
			Env:       map[string]string{},
			Definition: FileDefinition{
				Line: 1,
				File: "<file1>.json",
			},
		},
	}

	resolved, unresolved := ResolveInheritance(sample_programs)

	if len(resolved) != 2 {
		t.Errorf("Expected 2 resolved programs, but got: %d", len(resolved))
	}

	if len(unresolved) != 0 {
		t.Errorf("Expected 0 unresolved programs, but got: %d", len(unresolved))
	}
	if resolved[0].Name != "base" {
		t.Errorf("Expected resolved[0].Name to be 'base', but got: %s", resolved[0].Name)
	}

	if resolved[1].Name != "use1" {
		t.Errorf("Expected resolved[1].Name to be 'use1', but got: %s", resolved[1].Name)
	}
}

// TestResolveInheritsUnsetFields checks that a derived program keeps the base
// values for every field it leaves empty, and overrides the ones it sets.
func TestResolveInheritsUnsetFields(t *testing.T) {
	programs := []Program{
		{
			Name:      "base",
			Path:      "base-path",
			Args:      []string{"ls", "-l"},
			Cwd:       "/base/cwd",
			EnvAppend: map[string]string{"PATH": "/base/bin"},
		},
		{
			Inherit: "base",
			Name:    "derived",
			Args:    []string{"ls", "-a"},
			Cwd:     "/derived/cwd",
		},
	}

	resolved, unresolved := ResolveInheritance(programs)
	if len(unresolved) != 0 {
		t.Fatalf("Expected 0 unresolved programs, but got: %d", len(unresolved))
	}

	derived, found := findProgram(resolved, "derived")
	if !found {
		t.Fatalf("Expected 'derived' to be resolved, but got: %v", resolved)
	}

	if derived.Path != "base-path" {
		t.Errorf("Expected derived.Path to be inherited as 'base-path', but got: %s", derived.Path)
	}
	if !reflect.DeepEqual(derived.Args, []string{"ls", "-a"}) {
		t.Errorf("Expected derived.Args to be overridden to [ls -a], but got: %v", derived.Args)
	}
	if derived.Cwd != "/derived/cwd" {
		t.Errorf("Expected derived.Cwd to be overridden to '/derived/cwd', but got: %s", derived.Cwd)
	}
	if !reflect.DeepEqual(derived.EnvAppend, map[string]string{"PATH": "/base/bin"}) {
		t.Errorf("Expected derived.EnvAppend to be inherited, but got: %v", derived.EnvAppend)
	}
}

// TestResolveMergesEnvAppend checks that EnvAppend is merged key by key: the
// derived keys win, the base-only keys survive, and the base map is left
// untouched so its other derivations do not see the merge.
func TestResolveMergesEnvAppend(t *testing.T) {
	baseEnvAppend := map[string]string{"PATH": "/base/bin", "BASE_ONLY": "1"}
	programs := []Program{
		{
			Name:      "base",
			EnvAppend: baseEnvAppend,
		},
		{
			Inherit:   "base",
			Name:      "derived",
			EnvAppend: map[string]string{"PATH": "/derived/bin", "DERIVED_ONLY": "2"},
		},
	}

	resolved, unresolved := ResolveInheritance(programs)
	if len(unresolved) != 0 {
		t.Fatalf("Expected 0 unresolved programs, but got: %d", len(unresolved))
	}

	derived, found := findProgram(resolved, "derived")
	if !found {
		t.Fatalf("Expected 'derived' to be resolved, but got: %v", resolved)
	}

	want := map[string]string{"PATH": "/derived/bin", "BASE_ONLY": "1", "DERIVED_ONLY": "2"}
	if !reflect.DeepEqual(derived.EnvAppend, want) {
		t.Errorf("Expected derived.EnvAppend to be %v, but got: %v", want, derived.EnvAppend)
	}

	wantBase := map[string]string{"PATH": "/base/bin", "BASE_ONLY": "1"}
	if !reflect.DeepEqual(baseEnvAppend, wantBase) {
		t.Errorf("Expected the base EnvAppend to be left untouched as %v, but got: %v", wantBase, baseEnvAppend)
	}
}

// TestResolveReplacesEnv checks that Env is not merged: it describes a complete
// environment, so a derived program setting it drops the base keys.
func TestResolveReplacesEnv(t *testing.T) {
	programs := []Program{
		{
			Name: "base",
			Env:  map[string]string{"BASE_ONLY": "1"},
		},
		{
			Inherit: "base",
			Name:    "derived",
			Env:     map[string]string{"DERIVED_ONLY": "2"},
		},
	}

	resolved, unresolved := ResolveInheritance(programs)
	if len(unresolved) != 0 {
		t.Fatalf("Expected 0 unresolved programs, but got: %d", len(unresolved))
	}

	derived, found := findProgram(resolved, "derived")
	if !found {
		t.Fatalf("Expected 'derived' to be resolved, but got: %v", resolved)
	}

	want := map[string]string{"DERIVED_ONLY": "2"}
	if !reflect.DeepEqual(derived.Env, want) {
		t.Errorf("Expected derived.Env to be replaced with %v, but got: %v", want, derived.Env)
	}
}

// TestResolveInheritanceChain checks that a program inheriting from another
// derived program is resolved once its own base becomes available.
func TestResolveInheritanceChain(t *testing.T) {
	programs := []Program{
		{
			Inherit: "middle",
			Name:    "leaf",
		},
		{
			Inherit: "base",
			Name:    "middle",
			Cwd:     "/middle/cwd",
		},
		{
			Name: "base",
			Path: "base-path",
		},
	}

	resolved, unresolved := ResolveInheritance(programs)
	if len(unresolved) != 0 {
		t.Fatalf("Expected 0 unresolved programs, but got: %d", len(unresolved))
	}
	if len(resolved) != 3 {
		t.Fatalf("Expected 3 resolved programs, but got: %d", len(resolved))
	}

	leaf, found := findProgram(resolved, "leaf")
	if !found {
		t.Fatalf("Expected 'leaf' to be resolved, but got: %v", resolved)
	}
	if leaf.Path != "base-path" {
		t.Errorf("Expected leaf.Path to be inherited as 'base-path', but got: %s", leaf.Path)
	}
	if leaf.Cwd != "/middle/cwd" {
		t.Errorf("Expected leaf.Cwd to be inherited as '/middle/cwd', but got: %s", leaf.Cwd)
	}
}

// TestResolveMissingBase checks that a program whose base does not exist is
// reported as unresolved instead of silently dropped or looping forever.
func TestResolveMissingBase(t *testing.T) {
	programs := []Program{
		{
			Name: "base",
			Path: "base-path",
		},
		{
			Inherit: "does-not-exist",
			Name:    "orphan",
		},
	}

	resolved, unresolved := ResolveInheritance(programs)

	if len(resolved) != 1 {
		t.Errorf("Expected 1 resolved program, but got: %d", len(resolved))
	}
	if _, found := findProgram(resolved, "base"); !found {
		t.Errorf("Expected 'base' to be resolved, but got: %v", resolved)
	}

	if len(unresolved) != 1 {
		t.Fatalf("Expected 1 unresolved program, but got: %d", len(unresolved))
	}
	if unresolved[0].Name != "orphan" {
		t.Errorf("Expected unresolved[0].Name to be 'orphan', but got: %s", unresolved[0].Name)
	}
}

// TestResolveEmpty checks the degenerate case of no programs at all.
func TestResolveEmpty(t *testing.T) {
	resolved, unresolved := ResolveInheritance([]Program{})
	if len(resolved) != 0 {
		t.Errorf("Expected 0 resolved programs, but got: %d", len(resolved))
	}
	if len(unresolved) != 0 {
		t.Errorf("Expected 0 unresolved programs, but got: %d", len(unresolved))
	}
}
