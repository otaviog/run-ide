package program

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (o *Visibility) UnmarshalYAML(value *yaml.Node) error {
	var str string
	if err := value.Decode(&str); err != nil {
		return err
	}

	switch str {
	case "public":
		*o = Public
	case "private":
		*o = Private
	default:
		return fmt.Errorf("unsupported operating system: %s", str)
	}
	return nil
}
