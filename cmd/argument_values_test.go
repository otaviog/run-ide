package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	runide "github.com/otaviog/run-ide"
	"github.com/otaviog/run-ide/internal/program"
)

func TestArgumentValuesAsksOnce(t *testing.T) {
	const name = "image/SomeKind/ExtractKind/image.png"
	values, err := newArgumentValues(map[string]program.Argument{name: {}}, "/", argumentFlags{})
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	values.ask = func(string, program.Argument) (string, error) { asked++; return "x", nil }

	for range 2 {
		if got, ok, err := values.lookup(name); got != "x" || !ok || err != nil {
			t.Errorf("lookup() = %q, %v, %v", got, ok, err)
		}
	}
	if asked != 1 {
		t.Errorf("Expected one question, but got: %d", asked)
	}
}

func TestArgumentValuesStopsAskingAfterCancel(t *testing.T) {
	values, err := newArgumentValues(map[string]program.Argument{"a": {}, "b": {}}, "/", argumentFlags{})
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	values.ask = func(string, program.Argument) (string, error) { asked++; return "", errCanceled }

	for _, name := range []string{"a", "b"} {
		if _, _, err := values.lookup(name); !errors.Is(err, errCanceled) {
			t.Errorf("Expected errCanceled, but got: %v", err)
		}
	}
	if asked != 1 {
		t.Errorf("Expected one question, but got: %d", asked)
	}
}

func TestArgumentFlags(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	arguments := map[string]program.Argument{
		"s": {}, "n": {Type: program.Int}, "f": {Type: program.File}, "d": {Type: program.Directory},
	}

	valid := map[string]string{"s=a=b,c": "a=b,c", "n=-3": "-3", "f=f": filepath.Join(root, "f"), "d=" + root: root}
	for flag, want := range valid {
		values, err := newArgumentValues(arguments, root, argumentFlags{Arg: []string{flag}})
		if err != nil {
			t.Errorf("--arg %s: %v", flag, err)
			continue
		}
		if got := values.values[flag[:1]]; got != want {
			t.Errorf("--arg %s = %q, want %q", flag, got, want)
		}
	}

	for _, flag := range []string{"s", "unknown=1", "n=x", "f=missing", "f=.", "d=f"} {
		if _, err := newArgumentValues(arguments, root, argumentFlags{Arg: []string{flag}}); err == nil {
			t.Errorf("Expected --arg %s to fail", flag)
		}
	}
}

func TestArgumentDefaultsAreExpanded(t *testing.T) {
	arguments := map[string]program.Argument{
		"ok":     {DefaultValues: program.ArgumentDefaults{"${workspaceFolder}/a.mp4"}},
		"nested": {DefaultValues: program.ArgumentDefaults{"${arg:ok}"}},
	}
	values, err := newArgumentValues(arguments, "/work", argumentFlags{})
	if err != nil {
		t.Fatal(err)
	}

	if got, _, err := values.lookup("ok"); got != "/work/a.mp4" || err != nil {
		t.Errorf("lookup() = %q, %v", got, err)
	}
	if arguments["ok"].DefaultValues[0] != "${workspaceFolder}/a.mp4" {
		t.Error("Expected the project's own defaults to be left alone")
	}
	if _, _, err := values.lookup("nested"); err == nil {
		t.Error("Expected an error for a default that uses an argument")
	}
}

func TestSuggestArgument(t *testing.T) {
	arguments := map[string]program.Argument{"video/headPose": {}}

	got := suggestArgument(runide.UndefinedVariableError{Name: "video/headPose"}, arguments).Error()
	if want := "undefined variable ${video/headPose}, did you mean ${arg:video/headPose}?"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	got = suggestArgument(runide.UndefinedVariableError{Name: "other"}, arguments).Error()
	if want := "undefined variable ${other}"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
