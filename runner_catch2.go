package runide

import (
	"fmt"
	"slices"

	"run-ide/internal/catch2"
	"run-ide/internal/program"
	"run-ide/internal/tui"
)

// RunnerCatch2 lists the test cases of a Catch2 binary, lets the user pick
// which ones to run in a TUI, then runs the binary with those names as
// arguments. Catch2 treats each positional argument as a test spec, so passing
// several of them runs all of them.
type RunnerCatch2 struct{}

func (r RunnerCatch2) Run(prog program.Program) (RunStatus, error) {
	cases, err := catch2.ListTests(prog.Path)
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

	return RunLocal{}.Run(withTestArgs(prog, names))
}

// withTestArgs returns a copy of prog with the chosen test names appended to
// its arguments. The slice is cloned because append would otherwise be free to
// write into the array the project still holds.
func withTestArgs(prog program.Program, names []string) program.Program {
	prog.Args = append(slices.Clone(prog.Args), names...)
	return prog
}
