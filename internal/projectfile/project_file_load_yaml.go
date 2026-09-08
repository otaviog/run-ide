package projectfile

import (
	"log/slog"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadYaml(yamlFile string) (*ProjectFile, error) {
	slog.Info("Loading project unit file", "file", yamlFile)
	data, err := os.ReadFile(yamlFile)
	if err != nil {
		slog.Error("Failed to read project unit file", "file", yamlFile, "error", err)
		return nil, err
	}

	var unit ProjectFile
	slog.Info("Unmarshaling project unit YAML", "file", yamlFile)
	err = yaml.Unmarshal(data, &unit)
	if err != nil {
		slog.Error("Failed to unmarshal project unit YAML", "file", yamlFile, "error", err)
		return nil, err
	}

	return &unit, nil
}
