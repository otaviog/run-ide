package cmd

import (
	"github.com/spf13/cobra"

	runide "run-ide"
	"run-ide/internal/tui"
)

var runCmd = &cobra.Command{
	Use:   "run [target]",
	Short: "Run a target, picking one interactively when none is given",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		return runTarget(targetFrom(args))
	},
}

// runTarget loads the project, resolves name (asking the user when it is
// empty), and hands the program to the runner its type selects.
func runTarget(name string) error {
	project, workingDir, err := loadProject()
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

	exitCode = int(status)
	return nil
}
