package main

import (
	"fmt"
	"os"

	"github.com/yorokobi/yoro-cli/cmd/yoro"
)

func main() {
	if err := yoro.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
