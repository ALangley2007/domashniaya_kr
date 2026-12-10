package tests

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"dz/src/cli"
)

// TestCLI checks stream routing, exit codes, help, and unsupported arguments.
func TestCLI(t *testing.T) {
	cases := []struct {
		name, input, output string
		args                []string
		code                int
	}{
		{"success", "{1.0..5}", "- 1.0\n- 0.5\n", nil, cli.Success},
		{"syntax", "{1.0.}", "", nil, cli.Failure},
		{"semantic", "|unknown|", "", nil, cli.Failure},
		{"empty", "", "", nil, cli.Failure},
		{"help", "invalid", "Usage: config26 < input.conf > output.yaml\n", []string{"--help"}, cli.Success},
		{"argument", ".5", "", []string{"input.conf"}, cli.Failure},
		{"flag", ".5", "", []string{"--unknown"}, cli.Failure},
		{"extra", ".5", "", []string{"--help", "extra"}, cli.Failure},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := cli.Run(test.args, strings.NewReader(test.input), &stdout, &stderr)
			if code != test.code || stdout.String() != test.output {
				t.Fatalf("got code %d, stdout %q, stderr %q", code, &stdout, &stderr)
			}
			if (stderr.String() == "") != (code == cli.Success) {
				t.Fatalf("unexpected stderr for exit code %d: %q", code, &stderr)
			}
		})
	}
}

// brokenStream supplies deterministic I/O failures.
type brokenStream struct{}

// Read always returns an input error.
func (brokenStream) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}

// Write always returns an output error.
func (brokenStream) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

// TestIOErrors checks read, YAML write, and help write failures.
func TestIOErrors(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		input io.Reader
	}{
		{"read", nil, brokenStream{}},
		{"write", nil, strings.NewReader(".5")},
		{"help", []string{"--help"}, strings.NewReader("")},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var stderr bytes.Buffer
			code := cli.Run(test.args, test.input, brokenStream{}, &stderr)
			if code != cli.Failure || stderr.String() == "" {
				t.Fatalf("got code %d, stderr %q", code, &stderr)
			}
		})
	}
}

// TestExecutable verifies the real process, including OS exit status and streams.
func TestExecutable(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "config26")
	build := exec.Command("go", "build", "-o", binary, "../src")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	for _, name := range []string{"sensors", "graphics"} {
		t.Run(name, func(t *testing.T) {
			command := exec.Command(binary)
			command.Stdin = strings.NewReader(readFixture(t, name+".conf"))
			output, err := command.CombinedOutput()
			if err != nil || string(output) != readFixture(t, name+".yaml") {
				t.Fatalf("got %q, %v", output, err)
			}
		})
	}
	checkProcessFailure(t, binary)
}

// checkProcessFailure ensures malformed input leaves stdout empty and exits with 1.
func checkProcessFailure(t *testing.T, binary string) {
	t.Helper()
	command := exec.Command(binary)
	command.Stdin = strings.NewReader("{1.0.}")
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	var exitError *exec.ExitError
	err := command.Run()
	if !errors.As(err, &exitError) {
		t.Fatalf("expected exit error, got %v", err)
	}
	if exitError.ExitCode() != cli.Failure || stdout.String() != "" || stderr.String() == "" {
		t.Fatalf("got code %d, stdout %q, stderr %q", exitError.ExitCode(), &stdout, &stderr)
	}
}
