package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	runide "github.com/otaviog/run-ide"
	"github.com/otaviog/run-ide/internal/program"
	"github.com/otaviog/run-ide/internal/tui"
)

// errCanceled means the user quit a prompt. It ends the command quietly.
var errCanceled = errors.New("canceled")

// argumentFlags is embedded by the commands that launch a target.
type argumentFlags struct {
	Arg []string `name:"arg" sep:"none" placeholder:"NAME=VALUE" help:"Value for an argument of the project, instead of asking for it (repeatable)"`
}

// argumentValues finds the value of each argument a target uses: from --arg, or
// by asking the user. An argument is asked for once, however often it is used.
type argumentValues struct {
	arguments     map[string]program.Argument
	workspaceRoot string
	values        map[string]string
	err           error
	ask           func(name string, argument program.Argument) (string, error)
}

func newArgumentValues(arguments map[string]program.Argument, workspaceRoot string, flags argumentFlags) (*argumentValues, error) {
	values := &argumentValues{
		arguments:     arguments,
		workspaceRoot: workspaceRoot,
		values:        map[string]string{},
		ask:           askArgument,
	}

	for _, flag := range flags.Arg {
		name, value, found := strings.Cut(flag, "=")
		if !found {
			return nil, fmt.Errorf("--arg %s: expected NAME=VALUE", flag)
		}
		argument, known := arguments[name]
		if !known {
			return nil, fmt.Errorf("--arg %s: the project has no argument %q", flag, name)
		}
		checked, err := checkArgument(name, argument, value, workspaceRoot)
		if err != nil {
			return nil, err
		}
		values.values[name] = checked
	}
	return values, nil
}

// lookup is the runide.OnArgumentVarCallback of the variable table.
func (v *argumentValues) lookup(name string) (string, bool, error) {
	// The table goes on to the next placeholder after a failure. Repeating the
	// error keeps it from prompting again once the user has quit.
	if v.err != nil {
		return "", false, v.err
	}
	if value, ok := v.values[name]; ok {
		return value, true, nil
	}

	argument, ok := v.arguments[name]
	if !ok {
		return "", false, nil
	}

	argument, err := expandDefaults(name, argument, v.workspaceRoot)
	if err != nil {
		v.err = err
		return "", false, err
	}

	value, err := v.ask(name, argument)
	if err == nil {
		value, err = checkArgument(name, argument, value, v.workspaceRoot)
	}
	if err != nil {
		v.err = err
		return "", false, err
	}
	v.values[name] = value
	return value, true, nil
}

// expandDefaults replaces the placeholders in the default values of argument.
// Defaults cannot refer to other arguments, which rules out cycles.
func expandDefaults(name string, argument program.Argument, workspaceRoot string) (program.Argument, error) {
	table := runide.NewVariableTable(func(string) (string, bool, error) { return "", false, nil })
	runide.AddDefaultVariables(&table, workspaceRoot)

	expanded := make(program.ArgumentDefaults, 0, len(argument.DefaultValues))
	for _, value := range argument.DefaultValues {
		staged, err := table.StageString(value)
		if err != nil {
			// Not wrapped, so that suggestArgument does not propose an
			// argument, which would not work here either.
			return argument, fmt.Errorf("default of argument %s: %s", name, err.Error())
		}
		expanded = append(expanded, staged)
	}
	argument.DefaultValues = expanded
	return argument, nil
}

// suggestArgument points out a missing `arg:` prefix when err is about an
// undefined variable that has the name of an argument.
func suggestArgument(err error, arguments map[string]program.Argument) error {
	var undefined runide.UndefinedVariableError
	if !errors.As(err, &undefined) {
		return err
	}
	if _, ok := arguments[undefined.Name]; !ok {
		return err
	}
	return fmt.Errorf("%w, did you mean ${arg:%s}?", err, undefined.Name)
}

// askArgument only asks when there is something to decide: a single default is
// used as it is.
func askArgument(name string, argument program.Argument) (string, error) {
	if len(argument.DefaultValues) == 1 {
		return argument.DefaultValues[0], nil
	}

	title := name
	if argument.Description != "" {
		title += " - " + argument.Description
	}

	var value string
	var err error
	if len(argument.DefaultValues) == 0 {
		value, err = tui.RunTextPrompt(title)
	} else {
		value, err = tui.RunChoicePicker(title, argument.DefaultValues)
	}
	if err != nil {
		return "", fmt.Errorf("ask for argument %s (use --arg to set it): %w", name, err)
	}
	if value == "" {
		return "", errCanceled
	}
	return value, nil
}

// checkArgument validates value against the type of argument. Paths come back
// absolute, resolved from the workspace root, because the program may run in
// another directory.
func checkArgument(name string, argument program.Argument, value, workspaceRoot string) (string, error) {
	switch argument.Type {
	case program.Int:
		if _, err := strconv.Atoi(value); err != nil {
			return "", fmt.Errorf("argument %s: %q is not an integer", name, value)
		}

	case program.File, program.Directory:
		if !filepath.IsAbs(value) {
			value = filepath.Join(workspaceRoot, value)
		}
		info, err := os.Stat(value)
		if err != nil {
			return "", fmt.Errorf("argument %s: %w", name, err)
		}
		if wantDir := argument.Type == program.Directory; info.IsDir() != wantDir {
			kind := map[bool]string{true: "directory", false: "file"}
			return "", fmt.Errorf("argument %s: %s is a %s, not a %s", name, value, kind[info.IsDir()], kind[wantDir])
		}
	}
	return value, nil
}
