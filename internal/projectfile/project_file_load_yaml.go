package projectfile

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadYaml reads one project file. Keys that match no struct field are an error.
func LoadYaml(yamlFile string) (*ProjectFile, error) {
	slog.Info("Loading project unit file", "file", yamlFile)
	data, err := os.ReadFile(yamlFile)
	if err != nil {
		slog.Error("Failed to read project unit file", "file", yamlFile, "error", err)
		return nil, err
	}

	var unit ProjectFile
	slog.Info("Unmarshaling project unit YAML", "file", yamlFile)
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	err = decoder.Decode(&unit)
	// Decode reports an empty document as io.EOF; that is a valid, empty file.
	if err != nil && !errors.Is(err, io.EOF) {
		slog.Error("Failed to unmarshal project unit YAML", "file", yamlFile, "error", err)
		return nil, err
	}

	return &unit, nil
}
