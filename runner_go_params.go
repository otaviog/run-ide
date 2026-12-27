package runide

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// goParams is the `runner_params` of a `type: go` target.
type goParams struct {
	Mode goMode `yaml:"mode"`

	// Filter is a regular expression that limits which tests are offered. Only
	// valid in test mode.
	Filter string `yaml:"filter"`
}

// goMode says what the `program` of a Go target points at. The names are the
// ones Delve uses.
type goMode string

const (
	goModeDebug goMode = "debug" // A main package, built on demand. The default.
	goModeTest  goMode = "test"  // A package whose tests are built on demand.
	goModeExec  goMode = "exec"  // An already built binary.
)

func (m *goMode) UnmarshalYAML(value *yaml.Node) error {
	var str string
	if err := value.Decode(&str); err != nil {
		return err
	}

	switch mode := goMode(str); mode {
	case goModeDebug, goModeTest, goModeExec:
		*m = mode
		return nil
	default:
		return fmt.Errorf("unsupported go mode: %s", str)
	}
}
