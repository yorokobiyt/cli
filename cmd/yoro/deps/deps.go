package deps

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yorokobi/yoro-cli/internal/deps"
)

var Cmd = &cobra.Command{Use: "deps", Short: "Inspect dependencies"}

var listCmd = &cobra.Command{
	Use:   "list [path]",
	Args:  cobra.MaximumNArgs(1),
	Short: "List dependencies from manifest files",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}

		manifest := deps.DetectManifest(dir)
		if manifest == "" {
			fmt.Println("No supported manifest found (go.mod, package.json, Cargo.toml, requirements.txt, composer.json)")
			return nil
		}

		result, err := deps.ParseManifest(dir, manifest)
		if err != nil {
			return err
		}

		fmt.Print(deps.FormatResult(result))
		return nil
	},
}

func init() { Cmd.AddCommand(listCmd) }