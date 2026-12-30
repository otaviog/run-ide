package cmd

import (
	runide "github.com/otaviog/run-ide"
)

// runCmd is the `run-ide run [target]` command. It is also the default
// command, so `run-ide [target]` reaches it the same way.
type runCmd struct {
	Target string `arg:"" optional:"" help:"Target to run; omit to pick interactively"`
	argumentFlags
}

func (r runCmd) Run(configFiles []string, exitCode *int) error {
	return runTarget(r.Target, configFiles, r.argumentFlags, exitCode)
}

// runTarget resolves name and hands the program to the runner its type
// selects. The exit status of the launched program is written to exitCode, not
// returned as an error: a program that ran fine but exited nonzero shouldn't
// make run-ide itself report failure.
func runTarget(name string, configFiles []string, flags argumentFlags, exitCode *int) error {
	target, err := resolveTarget(name, configFiles, flags)
	if err != nil || target == nil {
		return err
	}

	runner, err := runide.RunnerFor(target.program)
	if err != nil {
		return err
	}

	status, err := runner.Run(target.program)
	if err != nil {
		return err
	}

	*exitCode = int(status)
	return nil
}
