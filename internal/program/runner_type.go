package program

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// RunnerType selects which runner executes a program. The zero value is
// LocalRunner, so a program that omits `type` just runs.
type RunnerType int

const (
	LocalRunner RunnerType = iota
	Catch2Runner
	LLDBRunner
	EmacsDAPRunner
)

var runnerTypeNames = map[string]RunnerType{
	"local":     LocalRunner,
	"catch2":    Catch2Runner,
	"lldb":      LLDBRunner,
	"emacs-dap": EmacsDAPRunner,
}

func (rt RunnerType) String() string {
	for name, value := range runnerTypeNames {
		if value == rt {
			return name
		}
	}
	return fmt.Sprintf("RunnerType(%d)", int(rt))
}

func (rt *RunnerType) UnmarshalYAML(value *yaml.Node) error {
	var str string
	if err := value.Decode(&str); err != nil {
		return err
	}

	parsed, ok := runnerTypeNames[str]
	if !ok {
		return fmt.Errorf("unsupported runner type: %s", str)
	}

	*rt = parsed
	return nil
}
