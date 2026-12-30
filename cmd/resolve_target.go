package cmd

import (
	"errors"

	runide "github.com/otaviog/run-ide"
	"github.com/otaviog/run-ide/internal/program"
	"github.com/otaviog/run-ide/internal/tui"
)

// resolvedTarget is a program ready to launch, with its variables expanded.
type resolvedTarget struct {
	program       program.Program
	workspaceRoot string
}

// resolveTarget loads the project and resolves name, asking the user when it
// is empty. It returns nil without an error when the user quits a prompt.
func resolveTarget(name string, configFiles []string, flags argumentFlags) (*resolvedTarget, error) {
	project, workspaceRoot, err := loadProject(configFiles)
	if err != nil {
		return nil, err
	}

	if name == "" {
		name, err = tui.RunTargetPicker(project.Names())
		if err != nil {
			return nil, err
		}
		if name == "" {
			return nil, nil
		}
	}

	prog, err := project.FindProgram(name)
	if err != nil {
		return nil, err
	}

	values, err := newArgumentValues(project.Arguments, workspaceRoot, flags)
	if err != nil {
		return nil, err
	}
	table := runide.NewVariableTable(values.lookup)
	runide.AddDefaultVariables(&table, workspaceRoot)

	prog, err = runide.ResolveVariables(prog, &table)
	if errors.Is(err, errCanceled) {
		return nil, nil
	}
	if err != nil {
		return nil, suggestArgument(err, project.Arguments)
	}

	return &resolvedTarget{program: prog, workspaceRoot: workspaceRoot}, nil
}
