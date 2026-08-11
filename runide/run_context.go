package runide

import (
	"fmt"
	"runtime"
)

func ResolvePrograms(programs []Program) (resolvedArray, unresolvedArray []Program) {
	programs = selectCurrentOsPrograms(programs)
	resolvedArray, unresolvedArray := filterProgramWithInhehint(programs)
	resolvedProgramsDict := makeProgramDict(resolvedPrograms)

	for len(unresolvedArray) > 0 {
		stillNotResolved := []Program{}
		for _, unresolved := range unresolvedArray {
			baseProgram, foundBase := resolvedProgramsDict[unresolved.Inherit]
			if foundBase {
				resolved := mergeProgram(baseProgram, unresolved)
				resolvedArray = append(resolvedArray, resolved)
			} else {
				stillNotResolved = append(stillNotResolved, unresolved)
			}
		}

		if len(stillNotResolved) == 0 {
			// Cant resolved all still missing unresolved programs
			return
		}
	}

	return
}

func selectCurrentOsPrograms(programs []Program) {
	currentOs, err = getOperatingSystem();
	if err != nil
	for _, program := range programs {
		
	}
}

func getOperatingSystem() (OperatingSystem, error) {
	switch runtime.GOOS {
	case "windows":
		return Windows, nil
	case "darwin":
		return MacOs, nil
	case "linux":
		return Linux, nil
	default:
		return AnyOS, fmt.Errorf("Unsupported OS")
	}
}

func filterProgramWithInhehint(programs []Program) (baseProgs, derivedProgs []Program) {
	for _, program := range programs {
		if program.Inherit == "" {
			baseProgs = append(baseProgs, program)
		} else {
			derivedProgs = append(derivedProgs, program)
		}
	}
	return
}

func makeProgramDict(programs []Program) map[string]Program {
	programDict := make(map[string]Program)

	for _, program := range programs {
		programDict[program.Name] = program
	}
	return programDict
}

func mergeProgram(base Program, dest Program) *Program {
	newProgram := base
	if dest.Path != "" {
		newProgram.Path = dest.Path
	}

	if dest.Args != nil {
		newProgram.Args = dest.Args
	}

	if dest.Cwd != "" {
		newProgram.Cwd = dest.Cwd
	}

	if dest.EnvAppend != nil {
		newProgram.EnvAppend = dest.EnvAppend
	}

	if dest.Env != nil {
	}

	return newProgram
}

func resolveArgs(program Program, args []Args) {
}
