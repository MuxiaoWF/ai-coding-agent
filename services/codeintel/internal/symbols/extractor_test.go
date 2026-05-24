package symbols

import (
	"testing"

	astpkg "ai-coding-agent/services/codeintel/internal/ast"
)

func TestExtractor_ExtractGoSymbols(t *testing.T) {
	parser := astpkg.NewParser()
	code := []byte(`package mypackage

import "fmt"

const MaxRetries = 3

var DefaultTimeout = 30

type Server struct {
    Host string
    Port int
}

func NewServer(host string) *Server {
    return &Server{Host: host}
}

func (s *Server) Start() error {
    fmt.Println("starting")
    return nil
}
`)

	goAST, err := parser.ParseGo(code)
	if err != nil {
		t.Fatalf("failed to parse Go code: %v", err)
	}

	extractor := NewExtractor()
	symbols := extractor.ExtractGo(goAST, "server.go")

	if len(symbols) == 0 {
		t.Fatal("expected at least one symbol")
	}

	// Build a map of symbol names for easy lookup
	byName := make(map[string]Symbol)
	for _, s := range symbols {
		byName[s.Name] = s
	}

	// Check package name
	for _, s := range symbols {
		if s.PackageName != "mypackage" {
			t.Errorf("expected package name 'mypackage', got '%s'", s.PackageName)
		}
	}

	// Check import
	imp, ok := byName["fmt"]
	if !ok {
		t.Error("expected to find 'fmt' import")
	} else if imp.Kind != "import" {
		t.Errorf("expected kind 'import', got '%s'", imp.Kind)
	}

	// Check constant
	c, ok := byName["MaxRetries"]
	if !ok {
		t.Error("expected to find 'MaxRetries' constant")
	} else if c.Kind != "constant" {
		t.Errorf("expected kind 'constant', got '%s'", c.Kind)
	}

	// Check variable
	v, ok := byName["DefaultTimeout"]
	if !ok {
		t.Error("expected to find 'DefaultTimeout' variable")
	} else if v.Kind != "variable" {
		t.Errorf("expected kind 'variable', got '%s'", v.Kind)
	}

	// Check type
	tp, ok := byName["Server"]
	if !ok {
		t.Error("expected to find 'Server' type")
	} else if tp.Kind != "type" {
		t.Errorf("expected kind 'type', got '%s'", tp.Kind)
	}

	// Check function
	fn, ok := byName["NewServer"]
	if !ok {
		t.Error("expected to find 'NewServer' function")
	} else if fn.Kind != "function" {
		t.Errorf("expected kind 'function', got '%s'", fn.Kind)
	} else if fn.Signature == "" {
		t.Error("expected non-empty signature for NewServer")
	}

	// Check method (pointer receiver *Server)
	m, ok := byName["(*Server).Start"]
	if !ok {
		t.Error("expected to find '(*Server).Start' method")
	} else if m.Kind != "method" {
		t.Errorf("expected kind 'method', got '%s'", m.Kind)
	}

	// Check line numbers are 1-based
	for _, s := range symbols {
		if s.LineStart < 1 {
			t.Errorf("expected 1-based LineStart for %s, got %d", s.Name, s.LineStart)
		}
		if s.LineEnd < s.LineStart {
			t.Errorf("expected LineEnd >= LineStart for %s, got %d < %d", s.Name, s.LineEnd, s.LineStart)
		}
	}
}

func TestExtractor_ExtractGoEmptyFile(t *testing.T) {
	parser := astpkg.NewParser()
	code := []byte(`package empty`)

	goAST, err := parser.ParseGo(code)
	if err != nil {
		t.Fatalf("failed to parse Go code: %v", err)
	}

	extractor := NewExtractor()
	symbols := extractor.ExtractGo(goAST, "empty.go")

	// Should have no symbols beyond the package (package isn't a symbol in our model)
	if len(symbols) != 0 {
		t.Errorf("expected 0 symbols for empty file, got %d", len(symbols))
	}
}

func TestExtractor_ExtractGoNil(t *testing.T) {
	extractor := NewExtractor()
	symbols := extractor.ExtractGo(nil, "nil.go")
	if symbols != nil {
		t.Errorf("expected nil symbols for nil AST, got %v", symbols)
	}
}

func TestExtractor_ExtractPythonSymbols(t *testing.T) {
	parser := astpkg.NewParser()
	code := []byte(`import os
from typing import List

class UserManager:
    def __init__(self, name):
        self.name = name

    def get_name(self):
        return self.name

def create_user(name, age):
    return UserManager(name)
`)

	mod, err := parser.ParsePython(code)
	if err != nil {
		t.Fatalf("failed to parse Python code: %v", err)
	}

	extractor := NewExtractor()
	symbols := extractor.ExtractPython(mod, "users.py")

	if len(symbols) == 0 {
		t.Fatal("expected at least one symbol")
	}

	byName := make(map[string][]Symbol)
	for _, s := range symbols {
		byName[s.Name] = append(byName[s.Name], s)
	}

	// Check import
	osImports := byName["os"]
	if len(osImports) == 0 {
		t.Error("expected to find 'os' import")
	} else if osImports[0].Kind != "import" {
		t.Errorf("expected kind 'import', got '%s'", osImports[0].Kind)
	}

	// Check class
	classes := byName["UserManager"]
	if len(classes) == 0 {
		t.Error("expected to find 'UserManager' class")
	} else if classes[0].Kind != "type" {
		t.Errorf("expected kind 'type', got '%s'", classes[0].Kind)
	}

	// Check function
	funcs := byName["create_user"]
	if len(funcs) == 0 {
		t.Error("expected to find 'create_user' function")
	} else if funcs[0].Kind != "function" {
		t.Errorf("expected kind 'function', got '%s'", funcs[0].Kind)
	}

	// Check file path
	for _, s := range symbols {
		if s.FilePath != "users.py" {
			t.Errorf("expected file path 'users.py', got '%s'", s.FilePath)
		}
	}
}

func TestExtractor_ExtractPythonEmpty(t *testing.T) {
	parser := astpkg.NewParser()
	mod, err := parser.ParsePython([]byte(""))
	if err != nil {
		t.Fatalf("failed to parse Python code: %v", err)
	}

	extractor := NewExtractor()
	symbols := extractor.ExtractPython(mod, "empty.py")

	if len(symbols) != 0 {
		t.Errorf("expected 0 symbols for empty file, got %d", len(symbols))
	}
}
