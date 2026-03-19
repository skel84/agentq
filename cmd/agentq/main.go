package main

import (
	"os"

	"github.com/skel84/agentq/internal/cli"
)

func main() {
	runner := cli.Runner{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
	os.Exit(runner.Run(os.Args[1:]))
}
