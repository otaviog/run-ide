package runide

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

type OnArgumentVarCallback func(arg string) (string, bool, error)

// VariableTable holds the values used to expand ${...} placeholders in a program definition.
type VariableTable struct {
	variables  map[string]string
	onArgument OnArgumentVarCallback
}

// UndefinedVariableError reports a placeholder nothing defines.
type UndefinedVariableError struct {
	Name string
}

func (e UndefinedVariableError) Error() string {
	return fmt.Sprintf("undefined variable ${%s}", e.Name)
}

// Matches a ${...} placeholder, capturing the variable name.
var variableRe = regexp.MustCompile(`\$\{([^}]*)\}`)

const (
	envVariablePrefix = "env:"
	argVariablePrefix = "arg:"
)

func NewVariableTable(onArgument OnArgumentVarCallback) VariableTable {
	return VariableTable{
		onArgument: onArgument,
		variables:  map[string]string{},
	}
}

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
	if value, ok, err := vt.getArgVariable(name); ok {
		return value, nil
	} else if err != nil {
		return "", err
	}

	if envVarValue, ok := getEnvVariable(name); ok {
		return envVarValue, nil
	}

	value, ok := vt.variables[name]
	if !ok {
		return "", UndefinedVariableError{Name: name}
	}

	return value, nil
}

func getEnvVariable(variable string) (string, bool) {
	if envVarName, found := strings.CutPrefix(variable, envVariablePrefix); found {
		value, ok := os.LookupEnv(envVarName)
		if !ok {
			return "", false
		}

		return value, true
	}
	return "", false
}

func (vt *VariableTable) getArgVariable(variable string) (string, bool, error) {
	argName, found := strings.CutPrefix(variable, argVariablePrefix)
	if !found {
		return "", false, nil
	}

	return vt.onArgument(argName)
}

func (vt *VariableTable) SetVariable(key, value string) {
	vt.variables[key] = value
}
