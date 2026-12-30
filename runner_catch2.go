package runide

import (
	"fmt"
	"slices"

	"github.com/otaviog/run-ide/internal/pickermemory"
	"github.com/otaviog/run-ide/internal/catch2"
	"github.com/otaviog/run-ide/internal/program"
	"github.com/otaviog/run-ide/internal/tui"
)

// RunnerCatch2 lets the user pick test cases of a Catch2 binary, then hands the
// binary to Next with arguments that select them. Next decides what happens to
// it: RunLocal runs the tests, RunnerDebug debugs them.
type RunnerCatch2 struct {
	Next Runner
}

// catch2Params is the `runner_params` of a `type: catch2` target.
type catch2Params struct {
	nativeParams `yaml:",inline"`

	// Filter is a Catch2 test spec that limits which tests are offered.
	Filter string `yaml:"filter"`
}

func (r RunnerCatch2) Run(prog program.Program) (RunStatus, error) {
	var params catch2Params
	if err := prog.RunnerParams.Decode(&params); err != nil {
		return RunError, fmt.Errorf("%s: %w", prog.Name, err)
	}

	prog, err := resolveNativeProgram(prog)
	if err != nil {
		return RunError, err
	}

	cases, err := catch2.ListTests(prog.Path, params.Filter, prog.Cwd, buildEnv(prog.Env, prog.EnvAppend))
	if err != nil {
		return RunError, err
	}
	if len(cases) == 0 && params.Filter != "" {
		return RunError, fmt.Errorf("%s has no test cases matching the filter %s", prog.Name, params.Filter)
	}
	if len(cases) == 0 {
		return RunError, fmt.Errorf("%s reported no test cases", prog.Name)
	}

	names, err := tui.RunTestPicker(cases, pickerKey(prog))
	if err != nil {
		return RunError, err
	}
	if len(names) == 0 {
		// The user quit the picker. Nothing ran, and that is not a failure.
		return 0, nil
	}

	return r.Next.Run(withTestSpec(prog, names))
}

// pickerKey identifies prog in the memory of the test picker. Running and
// debugging a target share it.
func pickerKey(prog program.Program) pickermemory.Key {
	return pickermemory.Key{File: prog.Definition.File, Program: prog.Name}
}

// withTestSpec returns a copy of prog whose arguments select the tests called
// names. The slice is cloned because append would otherwise be free to write
// into the array the project still holds.
func withTestSpec(prog program.Program, names []string) program.Program {
	prog.Args = append(slices.Clone(prog.Args), catch2.TestSpec(names))
	return prog
}
