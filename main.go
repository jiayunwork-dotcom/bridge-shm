// Command bridge-shm is a CLI for bridge structural-health monitoring vibration
// analysis.
package main

import (
	"os"

	"bridge-shm/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
