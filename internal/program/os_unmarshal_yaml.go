package program

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (o *OperatingSystem) UnmarshalYAML(value *yaml.Node) error {
	var str string
	if err := value.Decode(&str); err != nil {
		return err
	}

	switch str {
	case "linux":
		*o = Linux
	case "windows":
		*o = Windows
	case "macos":
		*o = MacOs
	default:
		return fmt.Errorf("unsupported operating system: %s", str)
	}
	return nil
}
