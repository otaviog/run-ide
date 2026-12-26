package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"
)

// listCmd is the `run-ide list` command.
type listCmd struct{}

func (listCmd) Run(configFiles []string) error {
	project, _, err := loadProject(configFiles)
	if err != nil {
		return err
	}

	out := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, prog := range project.PublicPrograms() {
		if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", prog.Name, prog.Type, prog.Path); err != nil {
			return err
		}
	}

	return out.Flush()
}
