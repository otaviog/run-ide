package cmd

import (
	"log/slog"
	"os"

	runide "run-ide"
	"run-ide/internal/config"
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

	allFiles := make([]string, len(files))
	for _, file := range files {
		if stat, err := os.Stat(file); err == nil {
			if stat.IsDir() {
				allFiles = append(allFiles, config.Discover(file))
			} else {
				allFiles = append(allFiles, file)
			}
		} else {
			slog.Warn("Cannot stat config file, ignoring", "file", file, "error", err)
		}
	}

	workingDir, err := reducePath(configDirs(files))
	if err != nil {
		return nil, "", err
	}
	slog.Debug("Loading project", "files", files, "workingDir", workingDir)
	project, err := runide.LoadProject(files...)
	return project, workingDir, err
}
