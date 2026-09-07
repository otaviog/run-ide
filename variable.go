package runide

import (
	"run-ide/internal/program"
)

func ResolveVariables(prog program.Program, table *VariableTable) (program.Program, error) {
	newProg := prog

	newProg.Args = make([]string, len(prog.Args))
	for _, arg := range prog.Args {
		staged, err := table.StageString(arg)
		if err != nil {
			return program.Program{}, err
		}
		newProg.Args = append(newProg.Args, staged)
	}

	if cwd, err := table.StageString(prog.Cwd); err != nil {
		newProg.Cwd = cwd
	} else {
		return program.Program{}, err
	}
	if path, err := table.StageString(prog.Path); err != nil {
		newProg.Path = path
	} else {
		return program.Program{}, err
	}

	return newProg, nil
}
