package program

import "maps"

// ResolveInheritance flattens every program's `inherit` chain. Programs whose
// base never becomes available are returned in unresolved
// so callers must inspect it or they vanish silently.
func ResolveInheritance(programs []Program) (resolved, unresolved []Program) {
	resolved, unresolved = partitionByInherit(programs)
	basesByName := indexByName(resolved)
	for len(unresolved) > 0 {
		pending := []Program{}
		for _, derived := range unresolved {
			base, foundBase := basesByName[derived.Inherit]
			if foundBase {
				merged := applyOverrides(base, derived)
				resolved = append(resolved, merged)
				basesByName[merged.Name] = merged
			} else {
				pending = append(pending, derived)
			}
		}
		if len(pending) == len(unresolved) {
			return resolved, pending
		}
		unresolved = pending
	}

	return
}

// partitionByInherit splits programs into the ones that need no resolution and
// the ones that still have a base to merge with.
func partitionByInherit(programs []Program) (roots, derived []Program) {
	for _, program := range programs {
		if program.Inherit == "" {
			roots = append(roots, program)
		} else {
			derived = append(derived, program)
		}
	}
	return
}

func indexByName(programs []Program) map[string]Program {
	byName := make(map[string]Program)

	for _, program := range programs {
		byName[program.Name] = program
	}
	return byName
}

// applyOverrides copies base and lets the non-empty fields of derived win.
// Definition is taken from derived so the source file/line keeps pointing at
// the derived declaration.
func applyOverrides(base Program, derived Program) Program {
	merged := base
	merged.Name = derived.Name
	merged.Inherit = derived.Inherit
	merged.Os = derived.Os
	merged.Definition = derived.Definition
	// Not inherited: private bases exist to be derived into public targets.
	merged.Visibility = derived.Visibility

	if derived.Type != LocalRunner {
		merged.Type = derived.Type
	}

	merged.RunnerParams = inheritRunnerParams(base, derived)

	if derived.Path != "" {
		merged.Path = derived.Path
	}

	if derived.Args != nil {
		merged.Args = derived.Args
	}

	if derived.Cwd != "" {
		merged.Cwd = derived.Cwd
	}

	// EnvAppend merges key by key, so a derived program can add a variable
	// without repeating the ones its base already set.
	if derived.EnvAppend != nil {
		merged.EnvAppend = mergeEnv(base.EnvAppend, derived.EnvAppend)
	}

	// Env replaces the whole set: it describes the complete environment, so a
	// derived program that sets it opts out of the base one entirely.
	if derived.Env != nil {
		merged.Env = derived.Env
	}

	return merged
}

// mergeEnv returns a new map holding base overlaid with derived. Copying is
// required because merged starts as a shallow copy of base, so mutating the map
// in place would leak into the base program and its other derivations.
func mergeEnv(base, derived map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(derived))
	maps.Copy(merged, base)
	maps.Copy(merged, derived)
	return merged
}
