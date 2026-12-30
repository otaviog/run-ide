package cmd

import (
	runide "github.com/otaviog/run-ide"
)

// debugCmd is the `run-ide debug [target]` command. The editor is a user
// preference, so it comes from a flag or the environment and never from the
// project file, which is shared between people using different editors.
type debugCmd struct {
	Target string `arg:"" optional:"" help:"Target to debug; omit to pick interactively"`
	With   string `required:"" enum:"emacs,vscode" env:"RUN_IDE_DEBUGGER" help:"Editor that hosts the debug session (emacs or vscode)"`
	argumentFlags
}

func (d debugCmd) Run(configFiles []string) error {
	editor, err := runide.DebugEditorFor(d.With)
	if err != nil {
		return err
	}

	target, err := resolveTarget(d.Target, configFiles, d.argumentFlags)
	if err != nil || target == nil {
		return err
	}

	debug := runide.RunnerDebug{Editor: editor, WorkspaceRoot: target.workspaceRoot}
	_, err = runide.DebugRunnerFor(target.program, debug).Run(target.program)
	return err
}
