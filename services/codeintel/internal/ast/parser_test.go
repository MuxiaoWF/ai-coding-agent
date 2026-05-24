package ast

import (
	"testing"
)

func TestParser_ParseGo(t *testing.T) {
	parser := NewParser()
	code := []byte(`package main

func Hello() string {
    return "hello"
}
`)

	goAST, err := parser.ParseGo(code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if goAST == nil {
		t.Fatal("expected GoAST to be non-nil")
	}
	if goAST.File == nil {
		t.Fatal("expected File to be non-nil")
	}
	if goAST.File.Name.Name != "main" {
		t.Errorf("expected package name 'main', got '%s'", goAST.File.Name.Name)
	}
	if len(goAST.File.Decls) == 0 {
		t.Fatal("expected at least one declaration")
	}
}

func TestParser_ParseGoSyntaxError(t *testing.T) {
	parser := NewParser()
	code := []byte(`package main

func broken( {
`)

	_, err := parser.ParseGo(code)
	if err == nil {
		t.Fatal("expected error for syntax error")
	}
}

func TestParser_ParsePython(t *testing.T) {
	parser := NewParser()
	code := []byte(`def hello():
    return 'hello'
`)

	mod, err := parser.ParsePython(code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mod == nil {
		t.Fatal("expected module to be non-nil")
	}
	if len(mod.Defs) != 1 {
		t.Fatalf("expected 1 definition, got %d", len(mod.Defs))
	}
	if mod.Defs[0].Name != "hello" {
		t.Errorf("expected def name 'hello', got '%s'", mod.Defs[0].Name)
	}
	if mod.Defs[0].Kind != "function" {
		t.Errorf("expected kind 'function', got '%s'", mod.Defs[0].Kind)
	}
}

func TestParser_ParsePythonUnsupportedLang(t *testing.T) {
	parser := NewParser()
	// Python parser doesn't have an "unsupported language" path since it's
	// regex-based, but we can verify it handles empty input gracefully.
	mod, err := parser.ParsePython([]byte(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mod.Defs) != 0 {
		t.Errorf("expected 0 definitions for empty input, got %d", len(mod.Defs))
	}
}
