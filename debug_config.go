package runide

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/otaviog/run-ide/internal/program"
)

// DebugAdapter is the kind of debugger a target needs. Each editor maps it to
// the name of its own integration.
type DebugAdapter int

const (
	AdapterLLDB DebugAdapter = iota
	AdapterDelve
)

// DebugConfig is a fully resolved debug session, independent of the editor
// that hosts it.
type DebugConfig struct {
	Adapter DebugAdapter
	Name    string
	Program string
	Mode    goMode // Delve only.
	Args    []string
	Cwd     string
	// InitCommands run before the program is loaded. LLDB only.
	InitCommands []string
	// Env holds the variables to set on top of the editor's environment. DAP
	// has no way to replace the environment, so a target that sets `env` still
	// sees the editor's other variables while being debugged.
	Env map[string]string
}

// NewDebugConfig picks the adapter from the type of prog and makes every path
// absolute, because the editor does not share run-ide's working directory.
func NewDebugConfig(prog program.Program) (DebugConfig, error) {
	config := DebugConfig{Adapter: AdapterLLDB}

	var err error
	if prog.Type == program.GoRunner {
		config.Adapter = AdapterDelve
		var params goParams
		prog, params, err = resolveGoProgram(prog)
		config.Mode = params.Mode
	} else if isGoTool(prog.Path) {
		return DebugConfig{}, fmt.Errorf("%s runs the go command, so debugging it would debug the Go toolchain and not your code: define a target with `type: go` and `program` set to your package", prog.Name)
	} else {
		var params nativeParams
		params, err = decodeNativeParams(prog)
		if err != nil {
			return DebugConfig{}, err
		}
		config.InitCommands = params.InitCommands
		prog, err = resolveNativeProgram(prog)
	}
	if err != nil {
		return DebugConfig{}, err
	}

	config.Name = prog.Name
	config.Program = prog.Path
	config.Args = prog.Args
	config.Cwd = prog.Cwd
	config.Env = debugEnv(prog.Env, prog.EnvAppend)
	return config, nil
}

func isGoTool(path string) bool {
	return strings.TrimSuffix(filepath.Base(path), ".exe") == "go"
}

// resolveNativeProgram makes the executable and cwd of prog absolute, finding
// them the way exec.Cmd does: bare names in PATH, relative paths from cwd.
func resolveNativeProgram(prog program.Program) (program.Program, error) {
	workingDir, err := filepath.Abs(prog.Cwd)
	if err != nil {
		return prog, fmt.Errorf("resolve cwd of %s: %w", prog.Name, err)
	}
	prog.Cwd = workingDir

	if prog.Path == "" {
		return prog, fmt.Errorf("%s does not set `program`", prog.Name)
	}
	if !filepath.IsAbs(prog.Path) && filepath.Base(prog.Path) != prog.Path {
		prog.Path = filepath.Join(workingDir, prog.Path)
	}

	path, err := exec.LookPath(prog.Path)
	if err != nil && !errors.Is(err, exec.ErrDot) {
		return prog, fmt.Errorf("find program of %s: %w", prog.Name, err)
	}
	prog.Path, err = filepath.Abs(path)
	return prog, err
}

// debugEnv returns the variables a target changes, with envAppend joined the
// same way buildEnv does it for a plain run.
func debugEnv(env, envAppend map[string]string) map[string]string {
	full := envSliceToMap(buildEnv(env, envAppend))
	changed := make(map[string]string, len(env)+len(envAppend))
	for _, names := range []map[string]string{env, envAppend} {
		for name := range names {
			changed[name] = full[name]
		}
	}
	return changed
}

// launchArguments renders config as a DAP launch configuration for the
// debugger registered as debuggerType.
func (config DebugConfig) launchArguments(debuggerType string) map[string]any {
	arguments := map[string]any{
		"type":    debuggerType,
		"request": "launch",
		"name":    config.Name,
		"program": config.Program,
		"cwd":     config.Cwd,
		// A nil slice would be encoded as null, which adapters reject.
		"args": append([]string{}, config.Args...),
	}

	switch config.Adapter {
	case AdapterDelve:
		arguments["mode"] = string(config.Mode)
		if config.Mode != goModeExec {
			// Delve runs `go build` from here; outside the module it would fail.
			arguments["dlvCwd"] = config.Program
		}
		if len(config.Env) > 0 {
			arguments["env"] = config.Env
		}
	case AdapterLLDB:
		if len(config.InitCommands) > 0 {
			arguments["initCommands"] = config.InitCommands
		}
		// Older lldb-dap versions, including the one Xcode ships, only take
		// the KEY=VALUE list form.
		if len(config.Env) > 0 {
			entries := envMapToSlice(config.Env)
			slices.Sort(entries)
			arguments["env"] = entries
		}
	}
	return arguments
}
