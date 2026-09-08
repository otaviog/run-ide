package runide

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"run-ide/internal/program"
)

func TestElispStringLiteralEscapesBackslashesAndQuotes(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", `hello`, `"hello"`},
		{"quote", `say "hi"`, `"say \"hi\""`},
		{"backslash", `C:\path`, `"C:\\path"`},
		{"json body", `{"a":"b\"c"}`, `"{\"a\":\"b\\\"c\"}"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := elispStringLiteral(tt.in); got != tt.want {
				t.Errorf("elispStringLiteral(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// fakeEmacsclient writes an executable "emacsclient" shell script to a temp
// dir, prepends that dir to PATH, and returns the script's body of the
// caller's choosing so tests never need a real Emacs daemon.
func fakeEmacsclient(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake emacsclient is a shell script")
	}

	fakeBin := t.TempDir()
	path := filepath.Join(fakeBin, "emacsclient")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatalf("write fake emacsclient: %v", err)
	}
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestRunnerEmacsDAPSurfacesEmacsclientStderr checks that a failing
// emacsclient call (most commonly: no Emacs daemon running) reports its own
// stderr rather than a bare exit-status error, since emacsclient's message
// ("can't find socket; have you started the server?") is the actionable part.
func TestRunnerEmacsDAPSurfacesEmacsclientStderr(t *testing.T) {
	fakeEmacsclient(t, "echo \"can't find socket; have you started the server?\" >&2\nexit 1\n")

	_, err := RunnerEmacsDAP{}.Run(program.Program{Name: "x", Path: "/bin/x"})
	if err == nil {
		t.Fatal("Expected an error when emacsclient fails, but got nil")
	}
	if !strings.Contains(err.Error(), "can't find socket") {
		t.Errorf("Expected error to surface emacsclient's stderr, but got: %v", err)
	}
}

// TestRunnerEmacsDAPSendsResolvedFields checks that the JSON payload handed to
// emacsclient carries the resolved program's actual fields, by capturing the
// `--eval` argument, unwrapping it from the elisp form and its string-literal
// escaping, and decoding it back into an emacsDebugPayload.
func TestRunnerEmacsDAPSendsResolvedFields(t *testing.T) {
	captured := filepath.Join(t.TempDir(), "captured-arg")
	fakeEmacsclient(t, fmt.Sprintf("printf '%%s' \"$2\" > %q\n", captured))

	prog := program.Program{
		Name: "x",
		Path: "/build/x",
		Args: []string{"--flag"},
		Cwd:  "/work",
	}
	if _, err := (RunnerEmacsDAP{}).Run(prog); err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	form, err := os.ReadFile(captured)
	if err != nil {
		t.Fatalf("read captured arg: %v", err)
	}

	var got emacsDebugPayload
	if err := json.Unmarshal([]byte(elispFormPayload(t, string(form))), &got); err != nil {
		t.Fatalf("unmarshal captured payload from form %q: %v", form, err)
	}

	want := emacsDebugPayload{Adapter: "lldb", Program: "/build/x", Args: []string{"--flag"}, Cwd: "/work"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("captured payload = %+v, want %+v", got, want)
	}
}

// elispFormPayload extracts the JSON string literal out of a
// `(run-ide-debug "...")` elisp form and undoes elispStringLiteral's quote
// escaping.
func elispFormPayload(t *testing.T, form string) string {
	t.Helper()
	prefix := "(" + emacsDebugFunction + ` "`
	const suffix = `")`
	if !strings.HasPrefix(form, prefix) || !strings.HasSuffix(form, suffix) {
		t.Fatalf("form %q does not look like %s...%s", form, prefix, suffix)
	}
	inner := form[len(prefix) : len(form)-len(suffix)]
	return strings.ReplaceAll(inner, `\"`, `"`)
}
