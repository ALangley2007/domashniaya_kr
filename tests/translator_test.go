package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dz/src/translator"
	"go.yaml.in/yaml/v3"
)

// translationCase pairs a complete source with its exact YAML representation.
type translationCase struct {
	source string
	yaml   string
}

// TestNumbers checks the precise decimal syntax and normalization.
func TestNumbers(t *testing.T) {
	checkTranslations(t, []translationCase{
		{".5", "0.5\n"},
		{"0.0", "0.0\n"},
		{"12.75", "12.75\n"},
		{"00.50", "0.50\n"},
		{"000.000", "0.000\n"},
		{"123.456", "123.456\n"},
		{"0.123456789012345678901234567890", "0.123456789012345678901234567890\n"},
	})
}

// TestArrays covers nesting, whitespace, and deterministic dot interpretation.
func TestArrays(t *testing.T) {
	checkTranslations(t, []translationCase{
		{"{}", "[]\n"},
		{"{ \t\r\n }", "[]\n"},
		{"{1.0}", "- 1.0\n"},
		{"{1.0.2.5}", "- 1.0\n- 2.5\n"},
		{"{1.0..5}", "- 1.0\n- 0.5\n"},
		{"{.5..75}", "- 0.5\n- 0.75\n"},
		{"{ 1.0. 2.5. .75 }", "- 1.0\n- 2.5\n- 0.75\n"},
		{"{ 1.0. { 2.0. 3.0 }. .5 }", "- 1.0\n- - 2.0\n  - 3.0\n- 0.5\n"},
		{"{{}.{{}.1.0}}", "- []\n- - []\n  - 1.0\n"},
		{"\n\t{1.0\r\n.\t.5}\n", "- 1.0\n- 0.5\n"},
	})
}

// TestConstants checks names, reference chains, array reuse, and scope.
func TestConstants(t *testing.T) {
	checkTranslations(t, []translationCase{
		{"(define rate 1.5)|rate|", "1.5\n"},
		{"(define _ .5)(define A1 |_|)|A1|", "0.5\n"},
		{"(define _limit 2.0)(define sensor_2 |_limit|)|sensor_2|", "2.0\n"},
		{"(define a .5)(define A 1.0){|a|.|A|}", "- 0.5\n- 1.0\n"},
		{"(define a {.5.1.0})|a|", "- 0.5\n- 1.0\n"},
		{"(define a {})(define b {|a|}){|b|.|a|}", "- - []\n- []\n"},
		{"(define a .5)(define b {|a|.{|a|}})|b|", "- 0.5\n- - 0.5\n"},
		{"(define define 1.0)|define|", "1.0\n"},
		{" ( define\tname\r\n{.5} )\n|name| ", "- 0.5\n"},
	})
}

// TestExamples ensures both domain examples match their checked-in YAML.
func TestExamples(t *testing.T) {
	for _, name := range []string{"sensors", "graphics"} {
		t.Run(name, func(t *testing.T) {
			source := readFixture(t, name+".conf")
			expected := readFixture(t, name+".yaml")
			checkTranslations(t, []translationCase{{source, expected}})
		})
	}
}

// readFixture loads one domain example relative to the tests directory.
func readFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "examples", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// checkTranslations verifies exact output and the numeric/sequence YAML types.
func checkTranslations(t *testing.T, cases []translationCase) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.source, func(t *testing.T) {
			output, err := translator.Translate(test.source)
			if err != nil {
				t.Fatal(err)
			}
			if string(output) != test.yaml {
				t.Fatalf("got %q, want %q", output, test.yaml)
			}
			checkYAMLTypes(t, output)
		})
	}
}

// checkYAMLTypes checks semantic node kinds without rounding through float64.
func checkYAMLTypes(t *testing.T, output []byte) {
	t.Helper()
	var document yaml.Node
	if err := yaml.Unmarshal(output, &document); err != nil {
		t.Fatal(err)
	}
	checkNumericTree(t, &document)
}

// checkNumericTree rejects strings, mappings, aliases, and other unexpected types.
func checkNumericTree(t *testing.T, node *yaml.Node) {
	t.Helper()
	switch node.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, child := range node.Content {
			checkNumericTree(t, child)
		}
	case yaml.ScalarNode:
		if node.Tag != "!!float" {
			t.Errorf("unexpected scalar tag %q", node.Tag)
		}
	default:
		t.Errorf("unexpected YAML node kind %d", node.Kind)
	}
}

// TestDecimalRange checks values outside float64 without overflow or underflow.
func TestDecimalRange(t *testing.T) {
	const digitCount = 400
	sources := []string{
		strings.Repeat("9", digitCount) + ".0",
		"0." + strings.Repeat("0", digitCount) + "1",
	}
	for _, source := range sources {
		output, err := translator.Translate(source)
		if err != nil {
			t.Fatal(err)
		}
		checkYAMLTypes(t, output)
		var document yaml.Node
		if err := yaml.Unmarshal(output, &document); err != nil {
			t.Fatal(err)
		}
		if document.Content[0].Value != source {
			t.Fatalf("decimal digits changed: %q", output)
		}
	}
}

// TestNestedArrays exercises substantial nesting without an application depth cap.
func TestNestedArrays(t *testing.T) {
	const depth = 128
	source := strings.Repeat("{", depth) + ".5" + strings.Repeat("}", depth)
	output, err := translator.Translate(source)
	if err != nil {
		t.Fatal(err)
	}
	checkYAMLTypes(t, output)
}
