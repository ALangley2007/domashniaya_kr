package tests

import (
	"errors"
	"strings"
	"testing"

	"dz/src/translator"
	"github.com/alecthomas/participle/v2"
)

// TestInvalidNumbers rejects entire malformed literals, including valid prefixes.
func TestInvalidNumbers(t *testing.T) {
	checkSyntaxErrors(t, []string{
		"1", "1.", ".", "+1.0", "-1.0", "1e3", "0x10", "1.0e3", "1.0abc",
		"NaN", "Inf", "1 .0", "1. 0", ". 5", "1.0.0", "1.0\x00", "１.０",
	})
}

// TestInvalidNames checks declaration and reference identifier boundaries.
func TestInvalidNames(t *testing.T) {
	checkSyntaxErrors(t, []string{
		"(define 1sensor 1.0).5", "(define sensor-rate 1.0).5", "(define датчик 1.0).5",
		"|1sensor|", "|sensor-rate|", "|датчик|", "|a b|", "| a|", "|a |", "||", "|a", "a|", "a",
	})
}

// TestInvalidArrays checks delimiters, separators, and ambiguous decimal sequences.
func TestInvalidArrays(t *testing.T) {
	checkSyntaxErrors(t, []string{
		"{", "}", "{1.0", "[1.0]", "{1.0,2.0}", "{1.0 2.0}", "{.1 .2}",
		"{1.0.}", "{.}", "{1.0.5}", "{1.0...5}", "{1.0..}", "{1.0.2.}",
		"{{1.0.}}", "{{1.0}.{2.0}", "{(define a 1.0).|a|}",
	})
}

// TestInvalidDocuments rejects extra roots, unsupported constructs, and declarations.
func TestInvalidDocuments(t *testing.T) {
	checkSyntaxErrors(t, []string{
		"", " \t\n", "(define a 1.0)", "1.0 2.0", "{}{}", "1.0(define a .5)",
		"(const a 1.0)|a|", "(Define a 1.0)|a|", "(define a)|a|", "(define 1.0)|a|",
		"(define a 1.0", "(define a=1.0)|a|", "(define a 1.0);|a|", "(define a{} )|a|",
		"true", "null", "\"text\"", "{a:1.0}", "# comment\n1.0", "1.0+2.0", "!1.0",
	})
}

// checkSyntaxErrors checks failure atomicity and source-aware syntax diagnostics.
func checkSyntaxErrors(t *testing.T, sources []string) {
	t.Helper()
	for _, source := range sources {
		t.Run(source, func(t *testing.T) {
			output, err := translator.Translate(source)
			if err == nil || output != nil {
				t.Fatalf("expected error and no output, got %q, %v", output, err)
			}
			var positioned participle.Error
			if !errors.As(err, &positioned) {
				t.Fatalf("missing position: %v", err)
			}
			if !strings.HasPrefix(err.Error(), "syntax: stdin:") {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}

// TestSemanticErrors checks order, case sensitivity, duplicates, and cycles.
func TestSemanticErrors(t *testing.T) {
	cases := []struct{ source, diagnostic string }{
		{"|unknown|", "unknown constant"},
		{"(define a |b|)(define b 1.0)|a|", "unknown constant"},
		{"(define a |a|)|a|", "unknown constant"},
		{"(define a |b|)(define b |a|)|a|", "unknown constant"},
		{"(define a .5)(define a 1.0)|a|", "already defined"},
		{"(define a .5)|A|", "unknown constant"},
		{"(define unused {|missing|}).5", "unknown constant"},
		{"{1.0.{|missing|}}", "unknown constant"},
	}
	for _, test := range cases {
		t.Run(test.source, func(t *testing.T) {
			output, err := translator.Translate(test.source)
			if err == nil || output != nil {
				t.Fatalf("expected semantic error, got %q, %v", output, err)
			}
			if !strings.Contains(err.Error(), test.diagnostic) || !strings.Contains(err.Error(), "stdin:") {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}

// TestErrorPositions verifies line and column after newlines for both error kinds.
func TestErrorPositions(t *testing.T) {
	for _, source := range []string{"{1.0.\n  -2.0}", "{1.0.\n  |missing|}"} {
		_, err := translator.Translate(source)
		if err == nil || !strings.Contains(err.Error(), "stdin:2:3:") {
			t.Fatalf("expected position 2:3, got %v", err)
		}
	}
}
