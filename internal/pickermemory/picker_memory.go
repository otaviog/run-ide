// Package pickermemory remembers, between runs, what the user chose in a picker.
package pickermemory

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

// Key identifies one remembered selection. Every component is optional: an
// empty one is part of the key like any other value. The zero Key identifies
// nothing, so nothing is remembered under it.
type Key struct {
	File    string `yaml:"file,omitempty"`    // Project file that defines the program.
	Program string `yaml:"program,omitempty"` // Name of the program.
}

// Memory is a YAML file of remembered selections.
type Memory struct {
	path string
}

type document struct {
	Entries []entry `yaml:"entries"`
}

type entry struct {
	Key   `yaml:",inline"`
	Tests []string `yaml:"tests"`
}

// Default returns the memory in the user's configuration directory, which
// depends on the OS: see os.UserConfigDir.
func Default() (Memory, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Memory{}, fmt.Errorf("locate picker memory: %w", err)
	}
	return Memory{path: filepath.Join(dir, "run-ide", "picker-memory.yaml")}, nil
}

// Recall returns the test names stored under key, or nil if there are none.
func (m Memory) Recall(key Key) ([]string, error) {
	if key == (Key{}) {
		return nil, nil
	}

	doc, err := m.read()
	if err != nil {
		return nil, err
	}
	if i := doc.index(key); i >= 0 {
		return doc.Entries[i].Tests, nil
	}
	return nil, nil
}

// Remember stores names under key, replacing what was there. A file it cannot
// parse is left untouched and reported as an error.
func (m Memory) Remember(key Key, names []string) error {
	if key == (Key{}) {
		return nil
	}

	doc, err := m.read()
	if err != nil {
		return err
	}
	if i := doc.index(key); i >= 0 {
		doc.Entries[i].Tests = names
	} else {
		doc.Entries = append(doc.Entries, entry{Key: key, Tests: names})
	}
	return m.write(doc)
}

// read returns an empty document when the file does not exist yet.
func (m Memory) read() (document, error) {
	var doc document
	data, err := os.ReadFile(m.path)
	if errors.Is(err, fs.ErrNotExist) {
		return doc, nil
	}
	if err != nil {
		return doc, fmt.Errorf("read picker memory: %w", err)
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return doc, fmt.Errorf("parse picker memory %s: %w", m.path, err)
	}
	return doc, nil
}

// write goes through a temporary file, so that another run-ide never reads a
// half-written one.
func (m Memory) write(doc document) error {
	var data bytes.Buffer
	encoder := yaml.NewEncoder(&data)
	encoder.SetIndent(2)
	if err := encoder.Encode(doc); err != nil {
		return fmt.Errorf("encode picker memory: %w", err)
	}

	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("write picker memory: %w", err)
	}
	temp, err := os.CreateTemp(dir, filepath.Base(m.path)+".*")
	if err != nil {
		return fmt.Errorf("write picker memory: %w", err)
	}
	// Fails harmlessly once the file has been renamed.
	defer func() { _ = os.Remove(temp.Name()) }()

	_, err = temp.Write(data.Bytes())
	if err := errors.Join(err, temp.Close()); err != nil {
		return fmt.Errorf("write picker memory: %w", err)
	}
	if err := os.Rename(temp.Name(), m.path); err != nil {
		return fmt.Errorf("write picker memory: %w", err)
	}
	return nil
}

func (d document) index(key Key) int {
	return slices.IndexFunc(d.Entries, func(e entry) bool { return e.Key == key })
}
