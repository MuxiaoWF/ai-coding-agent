package symbols

import (
	"testing"

	astpkg "ai-coding-agent/services/codeintel/internal/ast"
)

func findRel(rels []Relation, from, rel, to string) *Relation {
	for i := range rels {
		if rels[i].FromName == from && rels[i].Rel == rel && rels[i].ToName == to {
			return &rels[i]
		}
	}
	return nil
}

func TestExtractGoRelations(t *testing.T) {
	parser := astpkg.NewParser()
	code := []byte(`package mypackage

import "fmt"

const MaxRetries = 3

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

func helper() {
	NewServer("x")
}
`)

	goAST, err := parser.ParseGo(code)
	if err != nil {
		t.Fatalf("failed to parse Go code: %v", err)
	}

	rels := NewExtractor().ExtractGoRelations(goAST, "server.go")

	// calls: helper -> NewServer
	if r := findRel(rels, "helper", "calls", "NewServer"); r == nil {
		t.Errorf("expected helper calls NewServer, got %v", rels)
	}
	// uses: NewServer -> Server (type used in composite literal)
	if r := findRel(rels, "NewServer", "uses", "Server"); r == nil {
		t.Errorf("expected NewServer uses Server, got %v", rels)
	}
	// imports: (*Server).Start -> fmt
	if r := findRel(rels, "(*Server).Start", "imports", "fmt"); r == nil {
		t.Errorf("expected (*Server).Start imports fmt, got %v", rels)
	}
	// defines: Server -> (*Server).Start
	if r := findRel(rels, "Server", "defines", "(*Server).Start"); r == nil {
		t.Errorf("expected Server defines (*Server).Start, got %v", rels)
	}

	// Sanity: every relation must be one of the four declared kinds.
	for _, r := range rels {
		switch r.Rel {
		case "calls", "uses", "imports", "defines":
		default:
			t.Errorf("unexpected relation kind %q", r.Rel)
		}
		if r.ScopeFile != "server.go" {
			t.Errorf("expected ScopeFile server.go, got %q", r.ScopeFile)
		}
	}
}

func TestExtractGoRelations_NoBody(t *testing.T) {
	parser := astpkg.NewParser()
	code := []byte(`package empty

func Noop() {}
`)
	goAST, err := parser.ParseGo(code)
	if err != nil {
		t.Fatalf("failed to parse Go code: %v", err)
	}
	rels := NewExtractor().ExtractGoRelations(goAST, "empty.go")
	// No-op function with no body references -> no relations.
	if len(rels) != 0 {
		t.Errorf("expected 0 relations, got %v", rels)
	}
}

func TestExtractPythonRelations(t *testing.T) {
	parser := astpkg.NewParser()
	code := []byte(`import os
from collections import OrderedDict

class UserManager:
    def __init__(self, name):
        self.name = name

    def get_name(self):
        return self.name

def create_user(name):
    return UserManager(name)

def load():
    return os.getcwd()
`)
	mod, err := parser.ParsePython(code)
	if err != nil {
		t.Fatalf("failed to parse Python code: %v", err)
	}

	rels := NewExtractor().ExtractPythonRelations(mod, "users.py", code)

	// calls: create_user -> UserManager (constructor call)
	if r := findRel(rels, "create_user", "calls", "UserManager"); r == nil {
		t.Errorf("expected create_user calls UserManager, got %v", rels)
	}
	// imports: load -> os (os.getcwd() usage)
	if r := findRel(rels, "load", "imports", "os"); r == nil {
		t.Errorf("expected load imports os, got %v", rels)
	}

	// OrderedDict is imported but never referenced as mod.X, so no import edge for it.
	if r := findRel(rels, "", "imports", "OrderedDict"); r != nil {
		t.Errorf("did not expect an OrderedDict import edge, got %v", rels)
	}
}
