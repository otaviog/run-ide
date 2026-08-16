// Contains the shared data structure for a program definition.
package program

import "fmt"

type FileDefinition struct {
	Line int
	File string
}

func (fd FileDefinition) String() string {
	return fmt.Sprintf("%s:%d", fd.File, fd.Line)
}

type Program struct {
	Inherit    string            `yaml:"inherit"`
	Name       string            `yaml:"name"`
	Os         OperatingSystem   `yaml:"os"`
	Path       string            `yaml:"path"`
	Args       []string          `yaml:"args"`
	Cwd        string            `yaml:"cwd"`
	EnvAppend  map[string]string `yaml:"envAppend"`
	Env        map[string]string `yaml:"env"`
	Definition FileDefinition    `yaml:"-"`
}
