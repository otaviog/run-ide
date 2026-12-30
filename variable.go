package runide

import (
	"maps"
	"slices"

	"github.com/otaviog/run-ide/internal/program"
)

func ResolveVariables(prog program.Program, table *VariableTable) (program.Program, error) {
	newProg := prog

	newProg.Args = make([]string, 0, len(prog.Args))
	for _, arg := range prog.Args {
		staged, err := table.StageString(arg)
		if err != nil {
			return program.Program{}, err
		}
		newProg.Args = append(newProg.Args, staged)
	}

	cwd, err := table.StageString(prog.Cwd)
	if err != nil {
		return program.Program{}, err
	}
	newProg.Cwd = cwd

	path, err := table.StageString(prog.Path)
	if err != nil {
		return program.Program{}, err
	}
	newProg.Path = path

	newProg.Env, err = resolveEnv(prog.Env, table)
	if err != nil {
		return program.Program{}, err
	}

	newProg.EnvAppend, err = resolveEnv(prog.EnvAppend, table)
	if err != nil {
		return program.Program{}, err
	}

	newProg.RunnerParams, err = resolveRunnerParams(prog.RunnerParams, table)
	if err != nil {
		return program.Program{}, err
	}

	return newProg, nil
}

// resolveEnv expands the values of env. A nil map stays nil, because an empty
// `env` replaces the whole environment while a missing one keeps it. Names are
// visited in order, so that arguments are always asked for in the same one.
func resolveEnv(env map[string]string, table *VariableTable) (map[string]string, error) {
	if env == nil {
		return nil, nil
	}

	resolved := make(map[string]string, len(env))
	for _, name := range slices.Sorted(maps.Keys(env)) {
		value, err := table.StageString(env[name])
		if err != nil {
			return nil, err
		}
		resolved[name] = value
	}
	return resolved, nil
}

func resolveRunnerParams(params program.RunnerParams, table *VariableTable) (program.RunnerParams, error) {
	if params == nil {
		return nil, nil
	}

	resolved := make(program.RunnerParams, len(params))
	for name, value := range params {
		expanded, err := resolveParamValue(value, table)
		if err != nil {
			return nil, err
		}
		resolved[name] = expanded
	}
	return resolved, nil
}

// resolveParamValue expands the strings in value, including those in nested
// lists and maps. It builds new ones, since the project still holds the old.
func resolveParamValue(value any, table *VariableTable) (any, error) {
	switch value := value.(type) {
	case string:
		return table.StageString(value)

	case []any:
		items := make([]any, len(value))
		for i, item := range value {
			expanded, err := resolveParamValue(item, table)
			if err != nil {
				return nil, err
			}
			items[i] = expanded
		}
		return items, nil

	case map[string]any:
		return resolveRunnerParams(value, table)

	default:
		return value, nil
	}
}
