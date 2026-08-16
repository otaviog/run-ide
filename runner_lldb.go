package runide

import (
	"errors"

	"run-ide/internal/program"
)

// RunnerLLDB will launch a program under lldb-dap and hand the session over to
// an external DAP client (emacs, vi). The DAP plumbing lives in internal/dap;
// wiring it up is still pending, so Run reports that instead of pretending to
// debug anything.
type RunnerLLDB struct{}

var ErrLLDBNotImplemented = errors.New("lldb runner is not implemented yet")

func NewRunnerLLDB() (RunnerLLDB, error) {
	return RunnerLLDB{}, nil
}

func (r RunnerLLDB) Run(_ program.Program) (RunStatus, error) {
	return RunError, ErrLLDBNotImplemented
}
