package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

const (
	maxFileLines     = 1000
	maxLineChars     = 120
	maxFunctionLines = 40
	maxParameters    = 7
	maxComplexity    = 10
	baseComplexity   = 1
	noFields         = 0
)

// TestSourceRules enforces the measurable Go restrictions on project code and tests.
func TestSourceRules(t *testing.T) {
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && strings.HasPrefix(entry.Name(), ".") && path != ".." {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") {
			checkSourceFile(t, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// checkSourceFile checks file size, character widths, functions, and numeric comparisons.
func checkSourceFile(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) > maxFileLines {
		t.Errorf("%s: %d lines exceed %d", path, len(lines), maxFileLines)
	}
	for index, line := range lines {
		if utf8.RuneCountInString(line) > maxLineChars {
			t.Errorf("%s:%d: line exceeds %d characters", path, index+baseComplexity, maxLineChars)
		}
	}
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, path, data, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(node ast.Node) bool {
		checkNode(t, positions, node)
		return true
	})
}

// checkNode validates each function and comparison in the syntax tree.
func checkNode(t *testing.T, positions *token.FileSet, node ast.Node) {
	t.Helper()
	switch current := node.(type) {
	case *ast.FuncDecl:
		checkFunction(t, positions, current.Type, current.Body)
		if current.Doc == nil {
			t.Errorf("%s: function lacks Godoc", positions.Position(current.Pos()))
		}
	case *ast.FuncLit:
		checkFunction(t, positions, current.Type, current.Body)
	case *ast.BinaryExpr:
		checkComparison(t, positions, current)
	}
}

// checkFunction counts physical lines, declared parameters, and decision paths.
func checkFunction(t *testing.T, positions *token.FileSet, function *ast.FuncType, body *ast.BlockStmt) {
	t.Helper()
	start := positions.Position(function.Pos())
	lines := positions.Position(body.End()).Line - start.Line + baseComplexity
	if lines > maxFunctionLines {
		t.Errorf("%s: function has %d lines, limit %d", start, lines, maxFunctionLines)
	}
	if count := parameterCount(function.Params); count > maxParameters {
		t.Errorf("%s: function has %d parameters, limit %d", start, count, maxParameters)
	}
	if count := complexity(body); count > maxComplexity {
		t.Errorf("%s: complexity %d exceeds %d", start, count, maxComplexity)
	}
}

// parameterCount counts named and unnamed parameters, including variadic arguments.
func parameterCount(fields *ast.FieldList) int {
	count := 0
	for _, field := range fields.List {
		if len(field.Names) == noFields {
			count++
		} else {
			count += len(field.Names)
		}
	}
	return count
}

// complexity counts decisions using the usual Go cyclomatic complexity convention.
func complexity(body *ast.BlockStmt) int {
	count := baseComplexity
	ast.Inspect(body, func(node ast.Node) bool {
		switch current := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			count++
		case *ast.CaseClause:
			if current.List != nil {
				count++
			}
		case *ast.CommClause:
			if current.Comm != nil {
				count++
			}
		case *ast.BinaryExpr:
			if current.Op == token.LAND || current.Op == token.LOR {
				count++
			}
		}
		return true
	})
	return count
}

// checkComparison rejects literal numeric thresholds in comparison expressions.
func checkComparison(t *testing.T, positions *token.FileSet, expression *ast.BinaryExpr) {
	t.Helper()
	switch expression.Op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		if numericLiteral(expression.X) || numericLiteral(expression.Y) {
			t.Errorf("%s: numeric comparison must use a named constant", positions.Position(expression.Pos()))
		}
	}
}

// numericLiteral recognizes signed and parenthesized numeric literals as well.
func numericLiteral(expression ast.Expr) bool {
	switch current := expression.(type) {
	case *ast.BasicLit:
		return current.Kind == token.INT || current.Kind == token.FLOAT || current.Kind == token.IMAG
	case *ast.UnaryExpr:
		return numericLiteral(current.X)
	case *ast.ParenExpr:
		return numericLiteral(current.X)
	default:
		return false
	}
}
