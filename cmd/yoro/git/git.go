package git

import (
	"errors"
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{Use: "git", Short: "Inspect git repository"}

var summaryCmd = &cobra.Command{
	Use: "summary",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !isGitAvailable() {
			return errors.New("git not found in PATH. Please install Git from https://git-scm.com/")
		}
		out, err := exec.Command("git", "status", "--short").Output()
		if err != nil {
			return err
		}
		fmt.Print(string(out))
		return nil
	},
}

func isGitAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func GitVersion() (string, error) {
	if !isGitAvailable() {
		return "", errors.New("git not found in PATH")
	}
	out, err := exec.Command("git", "--version").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func init() { Cmd.AddCommand(summaryCmd) }