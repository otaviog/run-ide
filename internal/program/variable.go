package program

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// VariableTable holds the values used to expand ${...} placeholders in a program definition.
type VariableTable struct {
	Variables map[string]string
}

// Matches a ${...} placeholder, capturing the variable name.
var variableRe = regexp.MustCompile(`\$\{([^}]*)\}`)

const envVariablePrefix = "env:"

// StageString Expands every ${...} placeholder found in literal.
func (vt *VariableTable) StageString(literal string) (string, error) {
	var firstErr error

	staged := variableRe.ReplaceAllStringFunc(literal, func(match string) string {
		name := variableRe.FindStringSubmatch(match)[1]

		value, err := vt.lookup(name)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			return match
		}

		return value
	})

	if firstErr != nil {
		return "", firstErr
	}

	return staged, nil
}

func (vt *VariableTable) lookup(name string) (string, error) {
	if envVarName, ok := isEnvVariable(name); ok {
		return getEnvVariable(envVarName)
	}

	value, ok := vt.Variables[name]
	if !ok {
		return "", fmt.Errorf("undefined variable ${%s}", name)
	}

	return value, nil
}

func isEnvVariable(variable string) (string, bool) {
	return strings.CutPrefix(variable, envVariablePrefix)
}

func getEnvVariable(envVarName string) (string, error) {
	value, ok := os.LookupEnv(envVarName)
	if !ok {
		return "", fmt.Errorf("undefined environment variable %q", envVarName)
	}

	return value, nil
}
