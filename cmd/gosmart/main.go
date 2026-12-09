package main

import (
	"fmt"
	"os"

	"github.com/rnmz/gosmart/internal/adapters/cli"
	"github.com/rnmz/gosmart/internal/adapters/dev"
	"github.com/rnmz/gosmart/internal/platform"
)

func main() {
	repoSmart := dev.NewSmartReader(platform.New())
	rootCmd := cli.NewRootCommand(repoSmart)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
