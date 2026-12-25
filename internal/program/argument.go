package program

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// ArgumentType says what values an argument accepts. The zero value is String.
type ArgumentType int

const (
	String ArgumentType = iota
	Int
	File
	Directory
)

var argumentTypeNames = map[string]ArgumentType{
	"string":    String,
	"int":       Int,
	"file":      File,
	"directory": Directory,
}

func (at *ArgumentType) UnmarshalYAML(value *yaml.Node) error {
	var str string
	if err := value.Decode(&str); err != nil {
		return err
	}

	parsed, ok := argumentTypeNames[str]
	if !ok {
		return fmt.Errorf("line %d: unsupported argument type: %s", value.Line, str)
	}

	*at = parsed
	return nil
}

// Argument is a value the user provides at launch, written ${arg:name} in a
// program. Its name is its key in the `arguments` map of the project file.
type Argument struct {
	DefaultValues ArgumentDefaults `yaml:"default"`
	Type          ArgumentType     `yaml:"type"`
	Description   string           `yaml:"description"`
}

// ArgumentDefaults are the values offered to the user. In YAML it is a list, or
// a plain value when there is only one.
type ArgumentDefaults []string

func (defaults *ArgumentDefaults) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		return value.Decode((*[]string)(defaults))
	}

	var single string
	if err := value.Decode(&single); err != nil {
		return err
	}
	*defaults = ArgumentDefaults{single}
	return nil
}
