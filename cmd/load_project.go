package cmd

import (
	"log/slog"
	"os"

	runide "github.com/otaviog/run-ide"
	"github.com/otaviog/run-ide/internal/config"
)

// loadProject reads the project from the files given with --config, or from
// the ones discovered by walking up from the working directory.
func loadProject(files []string) (*runide.Project, string, error) {
	if len(files) == 0 {
		discovered, err := config.DiscoverFromCwd()
		if err != nil {
			return nil, "", err
		}
		files = discovered
	}

	allFiles := make([]string, 0, len(files))
	for _, file := range files {
		stat, err := os.Stat(file)
		if err != nil {
			slog.Warn("Cannot stat config file, ignoring", "file", file, "error", err)
			continue
		}
		if !stat.IsDir() {
			allFiles = append(allFiles, file)
			continue
		}
		discovered, err := config.Discover(file)
		if err != nil {
			return nil, "", err
		}
		allFiles = append(allFiles, discovered...)
	}

	workingDir, err := reducePath(configDirs(allFiles))
	if err != nil {
		return nil, "", err
	}
	slog.Debug("Loading project", "files", allFiles, "workingDir", workingDir)
	project, err := runide.LoadProject(allFiles...)
	return project, workingDir, err
}
