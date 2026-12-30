package runide

import "github.com/otaviog/run-ide/internal/program"

// RunnerDebug runs a program under a debugger hosted by Editor. Its status only
// says whether the session was handed over: run-ide does not see it end.
type RunnerDebug struct {
	Editor        DebugEditor
	WorkspaceRoot string
}

func (r RunnerDebug) Run(prog program.Program) (RunStatus, error) {
	config, err := NewDebugConfig(prog)
	if err != nil {
		return RunError, err
	}
	if err := r.Editor.Debug(config, r.WorkspaceRoot); err != nil {
		return RunError, err
	}
	return 0, nil
}

// DebugRunnerFor picks the runner that debugs prog. It is the counterpart of
// RunnerFor: every type goes to debug, but Catch2 binaries and Go test packages
// ask for the test cases first.
func DebugRunnerFor(prog program.Program, debug RunnerDebug) Runner {
	switch prog.Type {
	case program.Catch2Runner:
		return RunnerCatch2{Next: debug}
	case program.GoRunner:
		return RunnerGoTest{Next: debug}
	default:
		return debug
	}
}
