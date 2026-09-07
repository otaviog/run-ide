package cmd

import (
	"log/slog"
	"path/filepath"
	"strings"
)

func reducePath(paths []string) (string, error) {
	pathsSplit, err := splitIntoAbsPaths(paths)
	if err != nil {
		return "", err
	}
	return findCommonPrefix(pathsSplit), nil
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

// splitPathSegments breaks an absolute path into its root followed by each
// non-empty component, so that filepath.Join rebuilds the original path.
func splitPathSegments(absPath string) []string {
	volume := filepath.VolumeName(absPath)
	isSeparator := func(r rune) bool { return r == filepath.Separator }
	segments := strings.FieldsFunc(absPath[len(volume):], isSeparator)
	return segments
}

func findCommonPrefix(paths [][]string) string {
	if len(paths) == 0 {
		return ""
	} else if len(paths) == 1 {
		return string(filepath.Separator) + filepath.Join(paths[0]...)
	}

	commonPrefix := []string{}
	pathsLocal := paths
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

	return string(filepath.Separator) + filepath.Join(commonPrefix...)
}

func areSingleStringSliceEqual(a, b []string) bool {
	if len(a) > 0 && len(a) == len(b) {
		return a[0] == b[0]
	} else {
		return len(a) == len(b)
	}
}
