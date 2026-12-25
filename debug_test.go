package runide

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"run-ide/internal/program"
)

func TestNewDebugConfigGo(t *testing.T) {
	root := t.TempDir()
	config, err := NewDebugConfig(program.Program{
		Name: "x", Type: program.GoRunner, RunnerParams: testMode,
		Path: "./pkg", Cwd: root, Args: []string{"-run", "TestX"},
	})
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	want := map[string]any{
		"type": "go", "request": "launch", "name": "x", "mode": "test",
		"program": filepath.Join(root, "pkg"), "dlvCwd": filepath.Join(root, "pkg"),
		"cwd": root, "args": []string{"-test.run", "TestX"},
	}
	if got := config.launchArguments("go"); !reflect.DeepEqual(got, want) {
		t.Errorf("launchArguments() = %v, want %v", got, want)
	}
}

func TestNewDebugConfigMissingNativeProgram(t *testing.T) {
	_, err := NewDebugConfig(program.Program{Name: "x", Path: "./missing", Cwd: t.TempDir()})
	if err == nil {
		t.Fatal("Expected an error for a missing executable, but got nil")
	}
}

func TestNewDebugConfigRejectsGoTool(t *testing.T) {
	_, err := NewDebugConfig(program.Program{Name: "build", Path: "go", Args: []string{"build", "./..."}})
	if err == nil || !strings.Contains(err.Error(), "type: go") {
		t.Errorf("Expected an error pointing at `type: go`, but got: %v", err)
	}
}

func TestDebugEnvJoinsEnvAppend(t *testing.T) {
	t.Setenv("RUN_IDE_TEST_PATH", "/base")

	got := debugEnv(nil, map[string]string{"RUN_IDE_TEST_PATH": "/extra"})
	want := map[string]string{"RUN_IDE_TEST_PATH": "/base" + string(os.PathListSeparator) + "/extra"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("debugEnv() = %v, want %v", got, want)
	}
}

func TestElispStringLiteralEscapesBackslashesAndQuotes(t *testing.T) {
	got := elispStringLiteral(`{"a":"b\"c"}`)
	want := `"{\"a\":\"b\\\"c\"}"`
	if got != want {
		t.Errorf("elispStringLiteral() = %q, want %q", got, want)
	}
}

// TestDebugEmacsSurfacesStderr checks that the common failure, no Emacs server
// running, reports emacsclient's own message and not just an exit status.
func TestDebugEmacsSurfacesStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake emacsclient is a shell script")
	}
	bin := t.TempDir()
	script := "#!/bin/sh\necho \"can't find socket\" >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "emacsclient"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	err := DebugEmacs{}.Debug(DebugConfig{}, "")
	if err == nil || !strings.Contains(err.Error(), "can't find socket") {
		t.Errorf("Expected emacsclient's stderr in the error, but got: %v", err)
	}
}

// trickyArgs holds the characters that break when a URI is decoded the wrong
// number of times.
var trickyArgs = []string{"a b", "x&y=z", "1+1", "50%25", "#é"}

func TestVSCodeURIForGoRoundTrips(t *testing.T) {
	query := vscodeQuery(t, DebugConfig{Adapter: AdapterDelve, Args: trickyArgs})
	assertArgs(t, query, trickyArgs)
}

func TestVSCodeURIForLLDBRoundTrips(t *testing.T) {
	config := DebugConfig{Program: "/a&b", Args: trickyArgs}
	params, err := url.ParseQuery(vscodeQuery(t, config))
	if err != nil {
		t.Fatalf("parse query: %v", err)
	}
	if !reflect.DeepEqual(params["args"], trickyArgs) {
		t.Errorf("args = %q, want %q", params["args"], trickyArgs)
	}

	var got struct{ Program string }
	if err := json.Unmarshal([]byte(params.Get("config")), &got); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	if got.Program != config.Program {
		t.Errorf("program = %q, want %q", got.Program, config.Program)
	}
}

// vscodeQuery returns the query as VSCode hands it to an extension: percent
// decoded once.
func vscodeQuery(t *testing.T, config DebugConfig) string {
	t.Helper()
	uri, err := vscodeDebugURI(config)
	if err != nil {
		t.Fatalf("vscodeDebugURI: %v", err)
	}
	_, encoded, _ := strings.Cut(uri, "?")
	query, err := url.PathUnescape(encoded)
	if err != nil {
		t.Fatalf("decode query: %v", err)
	}
	return query
}

func assertArgs(t *testing.T, body string, want []string) {
	t.Helper()
	var got struct{ Args []string }
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(fmt.Errorf("decode %s: %w", body, err))
	}
	if !reflect.DeepEqual(got.Args, want) {
		t.Errorf("args = %q, want %q", got.Args, want)
	}
}
