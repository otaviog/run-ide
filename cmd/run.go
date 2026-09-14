package cmd

import (
	runide "run-ide"
	"run-ide/internal/tui"
)

// runCmd is the `run-ide run [target]` command. It is also the default
// command, so `run-ide [target]` reaches it the same way.
type runCmd struct {
	Target string `arg:"" optional:"" help:"Target to run; omit to pick interactively"`
}

func (r runCmd) Run(configFiles []string, exitCode *int) error {
	return runTarget(r.Target, configFiles, exitCode)
}

// runTarget loads the project, resolves name (asking the user when it is
// empty), and hands the program to the runner its type selects. The exit
// status of the launched program is written to exitCode, not returned as an
// error: a program that ran fine but exited nonzero shouldn't make run-ide
// itself report failure.
func runTarget(name string, configFiles []string, exitCode *int) error {
	project, workingDir, err := loadProject(configFiles)
	if err != nil {
		return err
	}

	if name == "" {
		name, err = tui.RunTargetPicker(project.Names())
		if err != nil {
			return err
		}
		if name == "" {
			return nil // The user quit the picker.
		}
	}

	prog, err := project.FindProgram(name)
	if err != nil {
		return err
	}

	runner, err := runide.RunnerFor(prog)
	if err != nil {
		return err
	}

	variableTable := getVariableTable(project.Arguments, workingDir)

	prog, err = runide.ResolveVariables(prog, variableTable)
	if err != nil {
		return err
	}

	status, err := runner.Run(prog)
	if err != nil {
		return err
	}

	*exitCode = int(status)
	return nil
}
