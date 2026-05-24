package ast

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

// GoAST wraps the parsed Go AST along with its file set.
type GoAST struct {
	FileSet *token.FileSet
	File    *ast.File
}

// Parser wraps Go's standard library parser and provides
// language-specific parsing for Go and Python.
type Parser struct{}

// NewParser creates a new Parser instance.
func NewParser() *Parser {
	return &Parser{}
}

// ParseGo parses Go source code using the standard go/parser.
// Returns a GoAST containing the file set and parsed AST.
func (p *Parser) ParseGo(content []byte) (*GoAST, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Go code: %w", err)
	}
	return &GoAST{FileSet: fset, File: file}, nil
}

// ParsePython parses Python source code using regex-based extraction.
// Returns a PythonModule with extracted definitions.
func (p *Parser) ParsePython(content []byte) (*PythonModule, error) {
	return parsePythonContent(content)
}
