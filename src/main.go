// Command config26 converts standard input from the variant 26 language to YAML.
package main

import (
	"os"

	"dz/src/cli"
)

// main connects the command-line interface to the process streams.
func main() {
	const argumentStart = 1
	os.Exit(cli.Run(os.Args[argumentStart:], os.Stdin, os.Stdout, os.Stderr))
}
