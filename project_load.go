package runide

import (
	"fmt"

	"run-ide/internal/program"
	"run-ide/internal/projectfile"
)

func LoadProject(initialFile string) (*Project, error) {
	firstProfileFile, err := projectfile.LoadYaml(initialFile)
	if err != nil {
		return nil, err
	}

	mergeUnits, err := projectfile.ResolveIncludes(*firstProfileFile, initialFile)
	if err != nil {
		return nil, err
	}

	osPrograms, err := program.ResolveOS(mergeUnits.Programs)
	if err != nil {
		return nil, err
	}

	resolved, unresolved := program.ResolveInheritance(osPrograms)
	if len(unresolved) > 0 {
		onUnresolvedPrograms(unresolved)
		return nil, fmt.Errorf("unresolved programs: %v", unresolved)
	}

	return &Project{
		Programs:  resolved,
		Arguments: mergeUnits.Arguments,
	}, nil
}

func onUnresolvedPrograms(unresolved []program.Program) {
	for _, program := range unresolved {
		EmitParseError(program.Definition,
			fmt.Sprintf("Program `%s` have unknow inherit `%s`\n", program.Name, program.Inherit))
	}
}
