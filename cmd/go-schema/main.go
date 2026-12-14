package main

import (
	"os"

	"github.com/mastaliyevmm/go-schema-cli/internal/cli"
)

func main() {
	if err := cli.NewRootCmd().Execute(); err != nil {
		cli.PrintError(err)
		os.Exit(1)
	}
}
