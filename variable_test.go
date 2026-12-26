package runide

import (
	"reflect"
	"testing"

	"run-ide/internal/program"
)

func noArgVariables(_ string) (string, bool, error) {
	return "", false, nil
}

// TestResolveVariablesExpandsFields checks that Args, Cwd and Path are all
// expanded, and that Args comes back the same length as the input — a
// regression check for a bug where Args was pre-allocated with make(len)
// and then appended to, doubling it with leading empty strings.
func TestResolveVariablesExpandsFields(t *testing.T) {
	table := NewVariableTable(noArgVariables)
	table.SetVariable("root", "/work")

	prog := program.Program{
		Name: "build",
		Path: "${root}/go",
		Args: []string{"build", "${root}/..."},
		Cwd:  "${root}",
	}

	resolved, err := ResolveVariables(prog, &table)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	if resolved.Path != "/work/go" {
		t.Errorf("Expected Path to be '/work/go', but got: %q", resolved.Path)
	}
	if resolved.Cwd != "/work" {
		t.Errorf("Expected Cwd to be '/work', but got: %q", resolved.Cwd)
	}
	want := []string{"build", "/work/..."}
	if !reflect.DeepEqual(resolved.Args, want) {
		t.Errorf("Expected Args to be %v, but got: %v", want, resolved.Args)
	}
}

// TestResolveVariablesReturnsErrorOnUndefinedVariable is the regression check
// for the inverted error branches: StageString failing on Cwd or Path used to
// be swallowed, returning a zeroed Program with a nil error instead of
// propagating the failure.
func TestResolveVariablesReturnsErrorOnUndefinedVariable(t *testing.T) {
	cases := map[string]program.Program{
		"cwd":  {Name: "x", Cwd: "${missing}"},
		"path": {Name: "x", Path: "${missing}"},
	}

	for name, prog := range cases {
		t.Run(name, func(t *testing.T) {
			table := NewVariableTable(noArgVariables)

			_, err := ResolveVariables(prog, &table)
			if err == nil {
				t.Fatal("Expected an error for an undefined variable, but got nil")
			}
		})
	}
}

func TestResolveVariablesExpandsRunnerParams(t *testing.T) {
	table := NewVariableTable(noArgVariables)
	table.SetVariable("tag", "math")
	params := program.RunnerParams{"filter": "[${tag}]", "n": 1, "nested": map[string]any{"list": []any{"${tag}"}}}

	resolved, err := ResolveVariables(program.Program{RunnerParams: params}, &table)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	want := program.RunnerParams{"filter": "[math]", "n": 1, "nested": program.RunnerParams{"list": []any{"math"}}}
	if !reflect.DeepEqual(resolved.RunnerParams, want) {
		t.Errorf("RunnerParams = %#v, want %#v", resolved.RunnerParams, want)
	}
	if params["filter"] != "[${tag}]" {
		t.Error("Expected the original params to be left alone")
	}
}
