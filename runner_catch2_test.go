package runide

import (
	"reflect"
	"testing"

	"github.com/otaviog/run-ide/internal/program"
)

func TestDebugRunnerForReusesDebugRunner(t *testing.T) {
	debug := RunnerDebug{Editor: DebugVSCode{}, WorkspaceRoot: "/work"}

	if got := DebugRunnerFor(program.Program{}, debug); got != debug {
		t.Errorf("Expected a local program to go straight to the debugger, but got: %#v", got)
	}
	if got, want := DebugRunnerFor(program.Program{Type: program.GoRunner}, debug), (RunnerGoTest{Next: debug}); got != want {
		t.Errorf("Expected %#v, but got: %#v", want, got)
	}
	want := RunnerCatch2{Next: debug}
	if got := DebugRunnerFor(program.Program{Type: program.Catch2Runner}, debug); got != want {
		t.Errorf("Expected %#v, but got: %#v", want, got)
	}
}

func TestWithTestSpecKeepsArgs(t *testing.T) {
	prog := program.Program{Args: append(make([]string, 0, 4), "--success")}
	got := withTestSpec(prog, []string{"a", "b"})

	if want := []string{"--success", "a,b"}; !reflect.DeepEqual(got.Args, want) {
		t.Errorf("Args = %q, want %q", got.Args, want)
	}
	if spare := prog.Args[:2][1]; spare != "" {
		t.Errorf("Expected the original array to be untouched, but found %q in it", spare)
	}
}
