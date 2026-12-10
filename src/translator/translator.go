package translator

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/alecthomas/participle/v2"
	"go.yaml.in/yaml/v3"
)

const (
	floatTag    = "!!float"
	sequenceTag = "!!seq"
	yamlIndent  = 2
)

// Translate parses the entire source, resolves constants, and returns YAML.
// Decimal digits are preserved exactly; errors include source positions.
// No output is returned when parsing or evaluation fails.
func Translate(source string) ([]byte, error) {
	doc, err := languageParser.ParseString("stdin", source)
	if err != nil {
		return nil, fmt.Errorf("syntax: %w", err)
	}
	root, err := evaluateDocument(doc)
	if err != nil {
		return nil, err
	}
	return encodeYAML(root)
}

// encodeYAML serializes a complete value before exposing any output.
func encodeYAML(root *yaml.Node) ([]byte, error) {
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(yamlIndent)
	if err := encoder.Encode(root); err != nil {
		return nil, fmt.Errorf("YAML: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("YAML: %w", err)
	}
	return output.Bytes(), nil
}

// evaluateDocument resolves declarations in order without exporting their names.
func evaluateDocument(doc *document) (*yaml.Node, error) {
	constants := make(map[string]*yaml.Node)
	for _, declaration := range doc.Definitions {
		if _, exists := constants[declaration.Name]; exists {
			return nil, participle.Errorf(declaration.Pos, "constant %q already defined", declaration.Name)
		}
		resolved, err := evaluate(declaration.Value, constants)
		if err != nil {
			return nil, err
		}
		constants[declaration.Name] = resolved
	}
	return evaluate(doc.Root, constants)
}

// evaluate builds immutable YAML nodes; references reuse resolved values.
func evaluate(input *value, constants map[string]*yaml.Node) (*yaml.Node, error) {
	switch {
	case input.Number != nil:
		return decimalNode(input.Number), nil
	case input.Array != nil:
		return evaluateArray(input.Array, constants)
	default:
		resolved, exists := constants[input.Reference.Name]
		if !exists {
			return nil, participle.Errorf(input.Reference.Pos, "unknown constant %q", input.Reference.Name)
		}
		return resolved, nil
	}
}

// evaluateArray preserves the order and nesting of all array elements.
func evaluateArray(input *array, constants map[string]*yaml.Node) (*yaml.Node, error) {
	result := &yaml.Node{Kind: yaml.SequenceNode, Tag: sequenceTag}
	for _, element := range input.Elements {
		resolved, err := evaluate(element, constants)
		if err != nil {
			return nil, err
		}
		result.Content = append(result.Content, resolved)
	}
	return result, nil
}

// decimalNode normalizes the integer part and preserves every fractional digit.
func decimalNode(input *number) *yaml.Node {
	whole := strings.TrimLeft(input.Whole, "0")
	if whole == "" {
		whole = "0"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: floatTag, Value: whole + "." + input.Fraction}
}
