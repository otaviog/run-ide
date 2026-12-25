package runide

import (
	"errors"
	"fmt"

	"run-ide/internal/program"
)

// ErrTargetNotFound is the sentinel every "no such target" failure must carry,
// so callers can branch on errors.Is instead of comparing message strings.
var ErrTargetNotFound = errors.New("target not found")

type Project struct {
	Programs  []program.Program
	Arguments map[string]program.Argument
}

// PublicPrograms returns the targets to offer to the user, in declaration
// order. FindProgram still finds the private ones.
func (p *Project) PublicPrograms() []program.Program {
	public := make([]program.Program, 0, len(p.Programs))
	for _, prog := range p.Programs {
		if prog.Visibility == program.Public {
			public = append(public, prog)
		}
	}
	return public
}

// Names lists the names of the public targets, in declaration order.
func (p *Project) Names() []string {
	programs := p.PublicPrograms()
	names := make([]string, 0, len(programs))
	for _, prog := range programs {
		names = append(names, prog.Name)
	}
	return names
}

// FindProgram returns the target called name.
//
// EXERCISE 1 — error wrapping (see EXERCISES.md).
// Return the matching program. When nothing matches, return an error that
// names the target the user asked for AND satisfies errors.Is(err,
// ErrTargetNotFound). Run: go test ./... -run TestFindProgram
func (p *Project) FindProgram(name string) (program.Program, error) {
	for _, prog := range p.Programs {
		if prog.Name == name {
			return prog, nil
		}
	}

	return program.Program{}, fmt.Errorf("%s: %w", name, ErrTargetNotFound)
}
