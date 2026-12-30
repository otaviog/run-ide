package runide

import (
	"fmt"
	"maps"

	"github.com/otaviog/run-ide/internal/program"
	"github.com/otaviog/run-ide/internal/projectfile"
)

// LoadProject reads every entry file, follows their `include` chains, then runs
// the two resolution passes: platform filtering first, inheritance second.
func LoadProject(entryFiles ...string) (*Project, error) {
	if len(entryFiles) == 0 {
		return nil, fmt.Errorf("no project files given")
	}

	var programs []program.Program
	arguments := map[string]program.Argument{}

	for _, entryFile := range entryFiles {
		merged, err := loadYamlFile(entryFile)
		if err != nil {
			return nil, err
		}

		programs = append(programs, merged.Programs...)
		maps.Copy(arguments, merged.Arguments)
	}

	osPrograms, err := program.ResolveOS(programs)
	if err != nil {
		return nil, err
	}

	resolved, unresolved := program.ResolveInheritance(osPrograms)
	if len(unresolved) > 0 {
		onUnresolvedPrograms(unresolved)
		return nil, fmt.Errorf("%d program(s) inherit from an unknown base", len(unresolved))
	}

	return &Project{
		Programs:  resolved,
		Arguments: arguments,
	}, nil
}

func loadYamlFile(entryFile string) (*projectfile.ProjectFile, error) {
	first, err := projectfile.LoadYaml(entryFile)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", entryFile, err)
	}

	merged, err := projectfile.ResolveIncludes(*first, entryFile)
	if err != nil {
		return nil, fmt.Errorf("resolve includes of %s: %w", entryFile, err)
	}

	return merged, nil
}

func onUnresolvedPrograms(unresolved []program.Program) {
	for _, prog := range unresolved {
		EmitParseError(prog.Definition,
			fmt.Sprintf("program `%s` inherits from unknown `%s`", prog.Name, prog.Inherit))
	}
}
