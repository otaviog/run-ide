// Package config locates the project definition files on disk.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const (
	singleFileName = ".run-ide.yml"
	DirectoryName  = ".run-ide"
)

// ErrNoConfig is returned when no project definition is reachable from the
// starting directory. Callers can match it with errors.Is.
var ErrNoConfig = fmt.Errorf("no %s or %s directory found", singleFileName, DirectoryName)

// Discover walks startDir and its parents looking for a project definition,
// stopping at the first directory that holds one. A .run-ide.yml yields that
// single file; a .run-ide/ directory yields every .yml it holds, sorted so the
// merge order is the same on every run and on every machine.
func Discover(startDir string) ([]string, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", startDir, err)
	}

	for {
		files, err := discoverIn(dir)
		if err != nil {
			return nil, err
		}
		if len(files) > 0 {
			return files, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, fmt.Errorf("looked in %s and its parents: %w", startDir, ErrNoConfig)
		}
		dir = parent
	}
}

// DiscoverFromCwd is Discover anchored at the process working directory.
func DiscoverFromCwd() ([]string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working directory: %w", err)
	}
	return Discover(cwd)
}

// discoverIn reports the definition files inside dir, or nil when dir holds
// neither form of project definition.
func discoverIn(dir string) ([]string, error) {
	single := filepath.Join(dir, singleFileName)
	if info, err := os.Stat(single); err == nil && !info.IsDir() {
		return []string{single}, nil
	}

	runDir := filepath.Join(dir, DirectoryName)
	info, err := os.Stat(runDir)
	if err != nil || !info.IsDir() {
		return nil, nil
	}

	return ymlFilesIn(runDir)
}

// ymlFilesIn lists the .yml/.yaml files of dir, sorted.
func ymlFilesIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		switch filepath.Ext(entry.Name()) {
		case ".yml", ".yaml":
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}

	sort.Strings(files)
	return files, nil
}
