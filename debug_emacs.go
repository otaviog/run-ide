package runide

import (
	"encoding/json"
	"fmt"
	"strings"
)

// emacsDebugFunction is the elisp function that receives the launch
// configuration as a JSON string. Users define it in their init file; the
// README has the definition.
const emacsDebugFunction = "run-ide-debug"

// DebugEmacs hands the session to dap-mode in a running Emacs server.
type DebugEmacs struct{}

func (DebugEmacs) Debug(config DebugConfig, _ string) error {
	body, err := json.Marshal(config.launchArguments(emacsDebuggerType(config.Adapter)))
	if err != nil {
		return fmt.Errorf("marshal launch configuration: %w", err)
	}

	form := fmt.Sprintf("(%s %s)", emacsDebugFunction, elispStringLiteral(string(body)))
	return runEditorCommand("emacsclient", "--eval", form)
}

// emacsDebuggerType is the name dap-mode registers each adapter under.
func emacsDebuggerType(adapter DebugAdapter) string {
	if adapter == AdapterDelve {
		return "go"
	}
	return "lldb-vscode"
}

// elispStringLiteral quotes s as an elisp string literal, escaping the two
// characters elisp's own string reader treats specially.
func elispStringLiteral(s string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
	return `"` + escaped + `"`
}
