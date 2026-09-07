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

// Names lists every target name, in declaration order.
func (p *Project) Names() []string {
	names := make([]string, 0, len(p.Programs))
	for _, prog := range p.Programs {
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
