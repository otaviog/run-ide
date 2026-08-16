package runide

import "run-ide/internal/program"

type RunnerCatch2 struct{}

func (r RunnerCatch2) Run(program program.Program) (RunStatus, error) {
	// Shows a TUI to select the test
	return -1, nil
}
