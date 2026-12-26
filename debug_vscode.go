package runide

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// DebugVSCode starts the session through a vscode:// URI, because the `code`
// command has no option to start debugging.
type DebugVSCode struct{}

func (DebugVSCode) Debug(config DebugConfig, workspaceRoot string) error {
	uri, err := vscodeDebugURI(config)
	if err != nil {
		return err
	}

	// VSCode delivers a URI to its most recently active window, so the window
	// of the project is brought up first.
	if err := runEditorCommand("code", workspaceRoot); err != nil {
		return err
	}
	return runEditorCommand("code", "--open-url", uri)
}

func vscodeDebugURI(config DebugConfig) (string, error) {
	if config.Adapter == AdapterDelve {
		return codeLLDBURI(config.launchArguments("go"))
	}
	return lldbDapURI(config.launchArguments("lldb-dap"))
}

// codeLLDBURI goes through the CodeLLDB extension (vadimcn.vscode-lldb). The Go
// extension handles no URIs, but CodeLLDB passes the configuration to VSCode
// without checking its type, so it can start any debugger. That is not
// documented behavior: if it ever breaks, run-ide needs its own extension.
func codeLLDBURI(arguments map[string]any) (string, error) {
	body, err := json.Marshal(arguments)
	if err != nil {
		return "", fmt.Errorf("marshal launch configuration: %w", err)
	}
	return "vscode://vadimcn.vscode-lldb/launch/config?" + url.PathEscape(string(body)), nil
}

// lldbDapURI goes through the LLVM extension
// (llvm-vs-code-extensions.lldb-dap). It ignores `args` and `initCommands`
// inside config, so they are sent as separate parameters.
func lldbDapURI(arguments map[string]any) (string, error) {
	query := url.Values{"args": arguments["args"].([]string)}
	delete(arguments, "args")
	if commands, ok := arguments["initCommands"].([]string); ok {
		query["initCommands"] = commands
		delete(arguments, "initCommands")
	}

	body, err := json.Marshal(arguments)
	if err != nil {
		return "", fmt.Errorf("marshal launch configuration: %w", err)
	}
	query.Set("config", string(body))

	// Escaped twice: VSCode decodes the query once before the extension parses
	// it as URL parameters.
	return "vscode://llvm-vs-code-extensions.lldb-dap/start?" + url.PathEscape(query.Encode()), nil
}
