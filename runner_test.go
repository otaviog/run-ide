package runide

import (
	"reflect"
	"testing"

	"run-ide/internal/program"
)

func TestRunnerForKnownTypes(t *testing.T) {
	cases := map[program.RunnerType]string{
		program.LocalRunner:    "runide.RunLocal",
		program.Catch2Runner:   "runide.RunnerCatch2",
		program.LLDBRunner:     "runide.RunnerLLDB",
		program.EmacsDAPRunner: "runide.RunnerEmacsDAP",
	}

	for runnerType, want := range cases {
		t.Run(runnerType.String(), func(t *testing.T) {
			runner, err := RunnerFor(program.Program{Name: "x", Type: runnerType})
			if err != nil {
				t.Fatalf("Expected no error, but got: %v", err)
			}
			if got := typeName(runner); got != want {
				t.Errorf("Expected a %s, but got: %s", want, got)
			}
		})
	}
}

// TestRunnerForUnknownTypeIsNil is the interesting one: an interface value
// holding a nil pointer of a concrete type is NOT equal to nil. If this fails
// while RunnerFor looks like it returns nothing, that is the trap firing.
func TestRunnerForUnknownTypeIsNil(t *testing.T) {
	runner, err := RunnerFor(program.Program{Name: "x", Type: program.RunnerType(42)})
	if err == nil {
		t.Fatal("Expected an error for an unknown runner type, but got nil")
	}
	if runner != nil {
		t.Errorf("Expected a nil Runner, but got a non-nil interface holding: %s", typeName(runner))
	}
}

func typeName(value any) string {
	if value == nil {
		return "<nil>"
	}
	return reflect.TypeOf(value).String()
}
