package runide

import (
	"errors"

	"run-ide/internal/program"
)

// RunnerCatch2 will show a TUI to pick a Catch2 test case before running it.
type RunnerCatch2 struct{}

var ErrCatch2NotImplemented = errors.New("catch2 runner is not implemented yet")

func (r RunnerCatch2) Run(_ program.Program) (RunStatus, error) {
	return RunError, ErrCatch2NotImplemented
}
