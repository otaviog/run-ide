package runide

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"os/exec"

	"run-ide/internal/program"
)

type RunLocal struct{}

func (r RunLocal) Run(program program.Program) (RunStatus, error) {
	var stdout, stderr bytes.Buffer

	cmd := exec.Command(program.Path, program.Args...)
	cmd.Dir = program.Cwd

	cmd.Env = append(convertEnvMapToArray(program.Env),
		appendToEnvVariables(program.EnvAppend)...)

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	slog.Info("Running program", "program", program.Name, "path", program.Path, "args", program.Args, "cwd", program.Cwd, "env", cmd.Env)
	err := cmd.Run()
	if err != nil {
		EmitRunError(program, err, stderr.String())
		slog.Error("Failed to run program", "error", err, "stderr", stderr.String())
		return -1, err
	}

	return RunStatus(cmd.ProcessState.ExitCode()), nil
}

func convertEnvMapToArray(envMap map[string]string) []string {
	array := []string{}
	for name, value := range envMap {
		array = append(array, formatGoEnvString(name, value))
	}

	return array
}

func appendToEnvVariables(envMap map[string]string) (array []string) {
	for envVar, value := range envMap {
		var newValue string
		if currentValue, ok := os.LookupEnv(envVar); ok {
			newValue = formatPathList(currentValue, value)
		} else {
			newValue = formatGoEnvString(envVar, value)
		}

		array = append(array, newValue)
	}
	return
}

func formatGoEnvString(varName, varValue string) string {
	return fmt.Sprintf("%s=%s", varName, varValue)
}

func formatPathList(name, head, tail string) string {
	return fmt.Sprintf("%s=%s%c%s", name, head, os.PathListSeparator, tail)
}
