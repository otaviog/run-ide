package runide

import (
	"fmt"
	"sync"

	"run-ide/internal/program"
)

type RunStatus int

const RunError RunStatus = -1

type Runner interface {
	Run(program program.Program) (RunStatus, error)
}

type register struct {
	mu      sync.Mutex
	runners map[program.RunnerType]Runner
}

var reg register = register{
	mu:      sync.Mutex{},
	runners: map[program.RunnerType]Runner{},
}

// RunnerFor picks the runner that executes prog, based on its `type` key.
//
// EXERCISE 2 — interfaces and the typed-nil trap (see EXERCISES.md).
// Return RunLocal for program.LocalRunner, RunnerCatch2 for
// program.Catch2Runner, RunnerLLDB for program.LLDBRunner, RunnerEmacsDAP for
// program.EmacsDAPRunner, and for anything else return a nil Runner plus an
// error. Getting the nil case right is the
// whole point: read the exercise notes before you write it.
// Run: go test ./... -run TestRunnerFor
func RunnerFor(prog program.Program) (Runner, error) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	if runner, ok := reg.runners[prog.Type]; ok {
		return runner, nil
	}

	var runner Runner
	switch prog.Type {
	case program.LocalRunner:
		runner = RunLocal{}
	case program.LLDBRunner:
		lldb, err := NewRunnerLLDB()
		if err != nil {
			return nil, err
		}
		runner = lldb
	case program.Catch2Runner:
		runner = RunnerCatch2{}
	case program.EmacsDAPRunner:
		runner = RunnerEmacsDAP{}
	default:
		return nil, fmt.Errorf("no runner for type %s", prog.Type)
	}

	reg.runners[prog.Type] = runner
	return runner, nil
}
