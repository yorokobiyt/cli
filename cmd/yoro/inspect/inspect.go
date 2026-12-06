package inspect

import (
	"github.com/spf13/cobra"

	"github.com/yorokobi/yoro-cli/internal/inspect"
)

var deep bool

var Cmd = &cobra.Command{
	Use:   "inspect [path]",
	Short: "Inspect a project",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		asJSON, _ := cmd.Flags().GetBool("json")
		inspect.RunAndPrint(dir, deep, asJSON)
		return nil
	},
}

func init() {
	Cmd.Flags().BoolVar(&deep, "deep", false, "deep inspection")
}
