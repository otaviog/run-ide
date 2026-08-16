package projectfile

import (
	"log/slog"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadYaml(yamlFile string) (*ProjectFile, error) {
	data, err := os.ReadFile(yamlFile)
	if err != nil {
		slog.Error("Failed to read project unit file", "file", yamlFile, "error", err)
		return nil, err
	}

	var unit ProjectFile
	err = yaml.Unmarshal(data, &unit)
	if err != nil {
		slog.Error("Failed to unmarshal project unit YAML", "file", yamlFile, "error", err)
		return nil, err
	}

	return &unit, nil
}
