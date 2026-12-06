package yoro

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/yorokobi/yoro-cli/cmd/yoro/config"
	"github.com/yorokobi/yoro-cli/cmd/yoro/deps"
	"github.com/yorokobi/yoro-cli/cmd/yoro/env"
	"github.com/yorokobi/yoro-cli/cmd/yoro/git"
	"github.com/yorokobi/yoro-cli/cmd/yoro/inspect"
	"github.com/yorokobi/yoro-cli/cmd/yoro/request"
)

var (
	cfgFile   string
	jsonOut   bool
	quiet     bool
	verbose   bool
	noColor   bool
	outputFile string
)

var rootCmd = &cobra.Command{
	Use:   "yoro",
	Short: "A production-grade developer toolkit",
	Long:  "Yoro CLI helps developers inspect projects, manage environment configurations, test APIs, analyze dependencies, inspect Git repositories and validate configuration files.",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.AddCommand(inspect.Cmd)
	rootCmd.AddCommand(env.Cmd)
	rootCmd.AddCommand(config.Cmd)
	rootCmd.AddCommand(request.Cmd)
	rootCmd.AddCommand(deps.Cmd)
	rootCmd.AddCommand(git.Cmd)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file")
	rootCmd.PersistentFlags().BoolVar(&jsonOut, "json", false, "output as JSON")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-essential output")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable color output")
	rootCmd.PersistentFlags().StringVarP(&outputFile, "output", "o", "", "write output to file")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			viper.AddConfigPath(home)
			viper.SetConfigName(".yoro")
		}
	}
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil && !quiet {
		// config optional
		_ = err
	}
}

func printResult(s string) {
	if outputFile != "" {
		_ = os.WriteFile(outputFile, []byte(s), 0644)
		return
	}
	fmt.Print(s)
}
