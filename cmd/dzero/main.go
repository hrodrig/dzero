package main

import (
	"fmt"
	"os"

	"github.com/hrodrig/dzero/internal/cli"
)

func main() {
	os.Exit(runMain())
}

func runMain() int {
	if err := cli.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
