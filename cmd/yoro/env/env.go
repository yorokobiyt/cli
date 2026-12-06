package env

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yorokobi/yoro-cli/internal/env"
)

var Cmd = &cobra.Command{
	Use:   "env",
	Short: "Manage environment variables",
}

var checkCmd = &cobra.Command{
	Use: "check",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print(env.Check("."))
		return nil
	},
}

var compareCmd = &cobra.Command{
	Use:  "compare [a] [b]",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		a, _, _ := env.ParseFile(args[0])
		b, _, _ := env.ParseFile(args[1])
		m, x := env.Compare(a, b)
		fmt.Println("missing:", m)
		fmt.Println("extra:", x)
		return nil
	},
}

var exampleCmd = &cobra.Command{
	Use: "example",
	RunE: func(cmd *cobra.Command, args []string) error {
		m, _, _ := env.ParseFile(".env")
		fmt.Print(env.GenerateExample(m))
		return nil
	},
}

func init() {
	Cmd.AddCommand(checkCmd, compareCmd, exampleCmd)
}
