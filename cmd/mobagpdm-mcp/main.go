//go:generate go-winres make --arch amd64

package main

import (
	"os"

	"mobagpdm/internal/agent"
)

func main() {
	runner := agent.NewMCPRunner(os.Stdout)
	if err := runner.Run(os.Stdin); err != nil {
		os.Exit(1)
	}
}