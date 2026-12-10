// Package cli provides the stream-based command-line interface.
package cli

import (
	"fmt"
	"io"

	"dz/src/translator"
)

const (
	// Success indicates successful translation.
	Success = 0
	// Failure indicates an argument, input, translation, or output error.
	Failure     = 1
	noArguments = 0
	usage       = "Usage: config26 < input.conf > output.yaml"
)

// Run reads stdin, writes YAML to stdout, and reports errors to stderr.
// The sole supported option is --help; all other arguments are rejected.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != noArguments {
		return handleArguments(args, stdout, stderr)
	}
	source, err := io.ReadAll(stdin)
	if err != nil {
		return report(stderr, fmt.Errorf("read stdin: %w", err))
	}
	output, err := translator.Translate(string(source))
	if err != nil {
		return report(stderr, err)
	}
	if _, err := stdout.Write(output); err != nil {
		return report(stderr, fmt.Errorf("write stdout: %w", err))
	}
	return Success
}

// handleArguments prints usage for --help or diagnoses unsupported arguments.
func handleArguments(args []string, stdout, stderr io.Writer) int {
	const helpArgumentCount = 1
	if len(args) == helpArgumentCount && args[0] == "--help" {
		if _, err := fmt.Fprintln(stdout, usage); err != nil {
			return report(stderr, err)
		}
		return Success
	}
	return report(stderr, fmt.Errorf("unsupported arguments; %s", usage))
}

// report writes one diagnostic and returns the failure exit code.
func report(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, err)
	return Failure
}
