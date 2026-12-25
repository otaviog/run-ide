// Package program holds the shared data structure for a program definition and
// the passes that resolve it: platform filtering, inheritance and variables.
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
	Inherit      string            `yaml:"inherit"`
	Name         string            `yaml:"name"`
	Type         RunnerType        `yaml:"type"`
	Os           OperatingSystem   `yaml:"os"`
	Path         string            `yaml:"program"`
	Args         []string          `yaml:"args"`
	Cwd          string            `yaml:"cwd"`
	EnvAppend    map[string]string `yaml:"envAppend"`
	Env          map[string]string `yaml:"env"`
	Visibility   Visibility        `yaml:"visibility"`
	RunnerParams RunnerParams      `yaml:"runner_params"`
	Definition   FileDefinition    `yaml:"-"`
}
