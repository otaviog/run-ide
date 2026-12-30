package runide

import (
	"fmt"
	"slices"
	"strings"

	"github.com/otaviog/run-ide/internal/gotest"
	"github.com/otaviog/run-ide/internal/program"
	"github.com/otaviog/run-ide/internal/tui"
	"github.com/otaviog/run-ide/internal/unittest"
)

// RunnerGoTest lets the user pick tests of a Go target in test mode, then hands
// the target to Next with arguments that select them. Next decides what happens
// to it: RunnerGo runs the tests, RunnerDebug debugs them.
//
// Targets in another mode, and those whose arguments already say which tests to
// run, go straight to Next.
type RunnerGoTest struct {
	Next Runner
}

func (r RunnerGoTest) Run(prog program.Program) (RunStatus, error) {
	resolved, params, err := resolveGoProgram(prog)
	if err != nil {
		return RunError, err
	}
	if params.Mode != goModeTest || selectsGoTests(resolved.Args) {
		return r.Next.Run(prog)
	}

	cases, err := listGoTests(resolved, params.Filter)
	if err != nil {
		return RunError, err
	}
	if len(cases) == 0 && params.Filter != "" {
		return RunError, fmt.Errorf("%s has no tests matching the filter %s", prog.Name, params.Filter)
	}
	if len(cases) == 0 {
		return RunError, fmt.Errorf("%s reported no tests", prog.Name)
	}

	names, err := tui.RunTestPicker(cases, pickerKey(prog))
	if err != nil {
		return RunError, err
	}
	if len(names) == 0 {
		// The user quit the picker. Nothing ran, and that is not a failure.
		return 0, nil
	}

	return r.Next.Run(withGoTests(prog, names))
}

// selectsGoTests reports whether args, already in the form the test binary
// expects, choose what to run.
func selectsGoTests(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		name, _, _ := strings.Cut(arg, "=")
		switch strings.TrimPrefix(name, "-") {
		case "-test.run", "-test.bench", "-test.fuzz", "-test.list",
			"test.run", "test.bench", "test.fuzz", "test.list":
			return true
		}
		return false
	})
}

// listGoTests builds the test binary of prog, a resolved program, and asks it
// for the tests matching filter, or for all of them when it is empty.
func listGoTests(prog program.Program, filter string) ([]unittest.TestCase, error) {
	binary, cleanup, err := buildTempGoPackage(prog, goModeTest)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	cases, err := gotest.ListTests(binary, filter, prog.Cwd, buildEnv(prog.Env, prog.EnvAppend))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", prog.Name, err)
	}
	return cases, nil
}

// withGoTests returns a copy of prog whose arguments select the tests called
// names. The flag goes first because the test binary stops reading flags at the
// first positional argument.
func withGoTests(prog program.Program, names []string) program.Program {
	prog.Args = append([]string{"-run", gotest.RunPattern(names)}, prog.Args...)
	return prog
}
