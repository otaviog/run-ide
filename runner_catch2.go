package runide

import (
	"fmt"
	"slices"

	"run-ide/internal/catch2"
	"run-ide/internal/program"
	"run-ide/internal/tui"
)

// RunnerCatch2 lets the user pick test cases of a Catch2 binary, then hands the
// binary to Next with arguments that select them. Next decides what happens to
// it: RunLocal runs the tests, RunnerDebug debugs them.
type RunnerCatch2 struct {
	Next Runner
}

func (r RunnerCatch2) Run(prog program.Program) (RunStatus, error) {
	prog, err := resolveNativeProgram(prog)
	if err != nil {
		return RunError, err
	}

	cases, err := catch2.ListTests(prog.Path, prog.Cwd, buildEnv(prog.Env, prog.EnvAppend))
	if err != nil {
		return RunError, err
	}
	if len(cases) == 0 {
		return RunError, fmt.Errorf("%s reported no test cases", prog.Name)
	}

	names, err := tui.RunTestPicker(cases)
	if err != nil {
		return RunError, err
	}
	if len(names) == 0 {
		// The user quit the picker. Nothing ran, and that is not a failure.
		return 0, nil
	}

	return r.Next.Run(withTestSpec(prog, names))
}

// withTestSpec returns a copy of prog whose arguments select the tests called
// names. The slice is cloned because append would otherwise be free to write
// into the array the project still holds.
func withTestSpec(prog program.Program, names []string) program.Program {
	prog.Args = append(slices.Clone(prog.Args), catch2.TestSpec(names))
	return prog
}
