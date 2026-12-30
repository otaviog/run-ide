// Package projectfile handles loading a single file.
package projectfile

import "github.com/otaviog/run-ide/internal/program"

type ProjectFile struct {
	Programs  []program.Program           `yaml:"programs"`
	Arguments map[string]program.Argument `yaml:"arguments"`
	Include   []string                    `yaml:"include"`
}
