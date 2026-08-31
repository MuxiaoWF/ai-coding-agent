package main

import (
	"context"
	"testing"

	"ai-coding-agent/proto"
)

// hasEdge reports whether the graph contains a directed edge with the given
// relation between symbols named fromName and toName.
func hasEdge(t *testing.T, s *server, fromName, rel, toName string) bool {
	t.Helper()
	for _, e := range s.symGraph.AllEdges() {
		fromSym, ok1 := s.symGraph.Get(e.From)
		toSym, ok2 := s.symGraph.Get(e.To)
		if !ok1 || !ok2 {
			continue
		}
		if fromSym.Name == fromName && e.Relation == rel && toSym.Name == toName {
			return true
		}
	}
	return false
}

func TestIndexFile_BuildsSymbolEdges(t *testing.T) {
	s := newServer(nil)
	code := `package mypackage

import "fmt"

type Server struct {
	Host string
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
`

	_, err := s.IndexFile(context.Background(), &proto.IndexFileRequest{
		FilePath: "server.go",
		Content:  code,
		Language: "go",
	})
	if err != nil {
		t.Fatalf("IndexFile failed: %v", err)
	}

	if len(s.symGraph.AllEdges()) == 0 {
		t.Fatal("expected at least one symbol edge, got none")
	}

	checks := []struct {
		from, rel, to string
	}{
		{"helper", "calls", "NewServer"},
		{"NewServer", "uses", "Server"},
		{"(*Server).Start", "imports", "fmt"},
		{"Server", "defines", "(*Server).Start"},
	}
	for _, c := range checks {
		if !hasEdge(t, s, c.from, c.rel, c.to) {
			t.Errorf("missing edge: %s --%s--> %s", c.from, c.rel, c.to)
		}
	}
}
