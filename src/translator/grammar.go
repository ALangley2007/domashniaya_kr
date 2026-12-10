// Package translator converts the variant 26 configuration language to YAML.
package translator

import (
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

// document contains declarations followed by exactly one exported value.
type document struct {
	Definitions []*definition `parser:"WS* (@@ WS*)*"`
	Root        *value        `parser:"@@ WS*"`
}

// definition binds an identifier to a value at translation time.
type definition struct {
	Pos   lexer.Position
	Name  string `parser:"'(' WS* 'define' WS+ @Ident WS+"`
	Value *value `parser:"@@ WS* ')'"`
}

// value is one of the three grammar alternatives.
type value struct {
	Number    *number    `parser:"@@"`
	Array     *array     `parser:"| @@"`
	Reference *reference `parser:"| @@"`
}

// number keeps decimal digits intact without floating-point conversion.
type number struct {
	Whole    string `parser:"@Digits?"`
	Fraction string `parser:"'.' @Digits"`
}

// array contains dot-separated values, including nested arrays.
type array struct {
	Elements []*value `parser:"'{' WS* (@@ WS* ('.' WS* @@ WS*)*)? '}'"`
}

// reference names a previously declared constant.
type reference struct {
	Pos  lexer.Position
	Name string `parser:"'|' @Ident '|'"`
}

// Whitespace remains visible so numbers and references cannot contain spaces.
var languageLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "WS", Pattern: `[ \t\r\n]+`},
	{Name: "Digits", Pattern: `[0-9]+`},
	{Name: "Ident", Pattern: `[_a-zA-Z][_a-zA-Z0-9]*`},
	{Name: "Punct", Pattern: `[(){}.|]`},
})

var languageParser = participle.MustBuild[document](participle.Lexer(languageLexer))
