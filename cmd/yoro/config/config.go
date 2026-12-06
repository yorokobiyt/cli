package config

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yorokobi/yoro-cli/internal/config"
)

var Cmd = &cobra.Command{Use: "config", Short: "Validate and convert config files"}

var validateCmd = &cobra.Command{
	Use:  "validate [file]",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Validate(args[0]); err != nil {
			return err
		}
		fmt.Println("valid")
		return nil
	},
}

var formatCmd = &cobra.Command{
	Use:  "format [file]",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		v, _, err := config.ReadFile(args[0])
		if err != nil {
			return err
		}
		out, err := config.FormatJSON(v, false)
		if err != nil {
			return err
		}
		fmt.Print(out)
		return nil
	},
}

var convertCmd = &cobra.Command{
	Use:  "convert [file]",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		to, _ := cmd.Flags().GetString("to")
		v, _, err := config.ReadFile(args[0])
		if err != nil {
			return err
		}
		out, err := config.Convert(v, to)
		if err != nil {
			return err
		}
		fmt.Print(out)
		return nil
	},
}

func init() {
	convertCmd.Flags().String("to", "json", "target format")
	Cmd.AddCommand(validateCmd, formatCmd, convertCmd)
}
