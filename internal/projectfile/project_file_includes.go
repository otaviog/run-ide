package projectfile

import (
	"maps"
	"path/filepath"

	"github.com/otaviog/run-ide/internal/program"
)

// ResolveIncludes walks the `include` chain of file — which was loaded from
// path — and merges every reachable file into a single ProjectFile.
//
// Include paths are resolved relative to the directory of the file that
// declares them, so a nested include is relative to its own file, not to the
// root one. Each file is loaded at most once: a repeated or cyclic include is
// skipped rather than reported as an error.
//
// Included programs come before the including file's own programs, and
// arguments of the including file override same-named arguments of anything
// it includes.
func ResolveIncludes(file ProjectFile, path string) (*ProjectFile, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	merged := &ProjectFile{Arguments: map[string]program.Argument{}}
	visited := map[string]bool{absPath: true}

	if err := mergeInto(merged, file, filepath.Dir(absPath), visited); err != nil {
		return nil, err
	}
	return merged, nil
}

// mergeInto merges src, and everything src includes, into dst. Relative
// includes of src are resolved against baseDir.
func mergeInto(dst *ProjectFile, src ProjectFile, baseDir string, visited map[string]bool) error {
	for _, include := range src.Include {
		path := include
		if !filepath.IsAbs(path) {
			path = filepath.Join(baseDir, path)
		}
		absPath, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if visited[absPath] {
			continue
		}
		visited[absPath] = true

		included, err := LoadYaml(absPath)
		if err != nil {
			return err
		}
		if err := mergeInto(dst, *included, filepath.Dir(absPath), visited); err != nil {
			return err
		}
	}

	dst.Programs = append(dst.Programs, src.Programs...)
	maps.Copy(dst.Arguments, src.Arguments)
	return nil
}
