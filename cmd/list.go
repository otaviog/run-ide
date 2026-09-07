package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List the targets defined in the project",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		project, _, err := loadProject()
		if err != nil {
			return err
		}

		out := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		for _, prog := range project.Programs {
			if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", prog.Name, prog.Type, prog.Path); err != nil {
				return err
			}
		}

		return out.Flush()
	},
}
