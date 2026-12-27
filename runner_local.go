package runide

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"

	"run-ide/internal/program"
)

type RunLocal struct{}

// Run executes prog and returns its exit status. A program that runs and exits
// nonzero is not a run-ide failure: its status comes back with a nil error, and
// only a launch failure (missing binary, bad cwd) returns RunError plus an
// error.
func (r RunLocal) Run(prog program.Program) (RunStatus, error) {
	cmd := exec.Command(prog.Path, prog.Args...)
	cmd.Dir = prog.Cwd
	cmd.Env = buildEnv(prog.Env, prog.EnvAppend)
	slog.Debug("Running command", "cmd", cmd.String())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	// stderr is streamed and captured at once, so the user sees it live and a
	// launch failure can still quote what the program said before dying.
	var stderr bytes.Buffer
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	slog.Debug("Running program", "program", prog.Name, "path", prog.Path, "args", prog.Args, "cwd", prog.Cwd)

	err := cmd.Run()

	//var exitErr *exec.ExitError
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return RunStatus(exitErr.ExitCode()), nil
	}
	if err != nil {
		EmitRunError(prog, err, stderr.String())
		slog.Error("Failed to run program", "error", err)
		return RunError, fmt.Errorf("run %s: %w", prog.Name, err)
	}

	return RunStatus(cmd.ProcessState.ExitCode()), nil
}

// buildEnv assembles the child environment. env, when set, replaces the whole
// environment; otherwise the runner's own environment is the base. envAppend
// then adds its entries on top, joining onto any value the base already has.
func buildEnv(env, envAppend map[string]string) []string {
	base := os.Environ()
	if env != nil {
		base = envMapToSlice(env)
	}

	if len(envAppend) == 0 {
		return base
	}

	baseValues := envSliceToMap(base)
	for name, value := range envAppend {
		if current, ok := baseValues[name]; ok && current != "" {
			value = joinPathList(current, value)
		}
		baseValues[name] = value
	}

	return envMapToSlice(baseValues)
}

func envMapToSlice(envMap map[string]string) []string {
	slice := make([]string, 0, len(envMap))
	for name, value := range envMap {
		slice = append(slice, formatEnvEntry(name, value))
	}

	return slice
}

// envSliceToMap parses "KEY=VALUE" entries back into a map. Entries without a
// separator are not environment variables and are dropped.
func envSliceToMap(entries []string) map[string]string {
	envMap := make(map[string]string, len(entries))
	for _, entry := range entries {
		name, value, found := strings.Cut(entry, "=")
		if !found {
			continue
		}
		envMap[name] = value
	}

	return envMap
}

// joinPathList appends tail after head using the platform list separator, the
// way PATH-like variables are extended.
func joinPathList(head, tail string) string {
	return fmt.Sprintf("%s%c%s", head, os.PathListSeparator, tail)
}

func formatEnvEntry(name, value string) string {
	return fmt.Sprintf("%s=%s", name, value)
}
