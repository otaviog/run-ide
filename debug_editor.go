package runide

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// DebugEditor starts a debug session inside an editor. The editor owns the
// debug adapter, the breakpoints and the UI. Debug returns once the session was
// handed over, without waiting for it to end.
type DebugEditor interface {
	Debug(config DebugConfig, workspaceRoot string) error
}

// DebugEditorFor returns the editor called name.
func DebugEditorFor(name string) (DebugEditor, error) {
	switch name {
	case "emacs":
		return DebugEmacs{}, nil
	case "vscode":
		return DebugVSCode{}, nil
	default:
		return nil, fmt.Errorf("unknown debug editor %q", name)
	}
}

// runEditorCommand runs an editor's command line client and includes what it
// printed to stderr in the error, since that is the part that says what to do.
func runEditorCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
