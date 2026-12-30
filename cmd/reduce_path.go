package cmd

import (
	"log/slog"
	"path/filepath"
	"slices"
	"strings"

	"github.com/otaviog/run-ide/internal/config"
)

// configDirs maps each config file to the directory that should serve as
// ${workspaceRoot}, so reducePath computes their common ANCESTOR DIRECTORY
// rather than treating a lone or duplicated file path as if it were already
// a directory (${workspaceRoot} must be a directory: exec.Cmd.Dir rejects a
// file with ENOTDIR).
func configDirs(files []string) []string {
	dirs := make([]string, len(files))
	for i, file := range files {
		dirs[i] = workspaceDir(file)
	}
	return dirs
}

// workspaceDir returns the directory a config file's own directory sits in,
// unless that directory is a .run-ide directory (the directory form of
// config discovery): .run-ide holds the project's config files, it isn't
// the project itself, so its parent is the real workspace root.
func workspaceDir(file string) string {
	dir := filepath.Dir(file)
	if filepath.Base(dir) == config.DirectoryName {
		return filepath.Dir(dir)
	}
	return dir
}

func reducePath(paths []string) (string, error) {
	pathsSplit, err := splitIntoAbsPaths(paths)
	if err != nil {
		return "", err
	}
	if len(pathsSplit) == 0 {
		return "", nil
	}
	return string(filepath.Separator) + findCommonPrefix(pathsSplit), nil
}

func splitIntoAbsPaths(paths []string) ([][]string, error) {
	splitted := make([][]string, len(paths))
	for i, path := range paths {
		absPath, err := filepath.Abs(path)
		if err != nil {
			slog.Error("cannot get absolute path", "path", path, "error", err)
			return [][]string{}, err
		}
		splitted[i] = splitPathSegments(absPath)
	}
	return splitted, nil
}

// splitPathSegments breaks an absolute path into its non-empty components,
// dropping the volume name and the root.
func splitPathSegments(absPath string) []string {
	volume := filepath.VolumeName(absPath)
	isSeparator := func(r rune) bool { return r == filepath.Separator }
	segments := strings.FieldsFunc(absPath[len(volume):], isSeparator)
	return segments
}

// findCommonPrefix joins the leading components shared by every path. The
// result has no leading separator, and is empty when nothing is shared.
func findCommonPrefix(paths [][]string) string {
	if len(paths) == 0 {
		return ""
	} else if len(paths) == 1 {
		return filepath.Join(paths[0]...)
	}

	commonPrefix := []string{}
	pathsLocal := slices.Clone(paths) // the loop below reslices its entries
	foundMismatch := false
	for {
		var firstPathName []string
		if len(pathsLocal[0]) > 0 {
			firstPathName = []string{pathsLocal[0][0]}
		}

		for _, path := range pathsLocal[1:] {
			if len(path) == 0 || !areSingleStringSliceEqual([]string{path[0]}, firstPathName) {
				foundMismatch = true
				break
			}
		}
		if foundMismatch {
			break
		}

		if firstPathName != nil {
			commonPrefix = append(commonPrefix, firstPathName[0])
		} else {
			break
		}

		for i, path := range pathsLocal {
			pathsLocal[i] = path[1:]
		}
	}

	return filepath.Join(commonPrefix...)
}

func areSingleStringSliceEqual(a, b []string) bool {
	if len(a) > 0 && len(a) == len(b) {
		return a[0] == b[0]
	}
	return len(a) == len(b)
}
