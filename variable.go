package runide

import (
	"run-ide/internal/program"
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

	return newProg, nil
}
