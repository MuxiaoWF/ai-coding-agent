package graph

import (
	"testing"

	"ai-coding-agent/services/codeintel/internal/symbols"
)

func TestGraph_AddAndFind(t *testing.T) {
	g := New()

	sym1 := symbols.Symbol{
		Name:     "DoWork",
		Kind:     "function",
		FilePath: "main.go",
		LineStart: 10,
		LineEnd:   20,
		Signature: "func DoWork() error",
	}
	sym2 := symbols.Symbol{
		Name:     "DoWork",
		Kind:     "method",
		FilePath: "worker.go",
		LineStart: 5,
		LineEnd:   15,
		Signature: "func (w *Worker) DoWork() error",
	}
	sym3 := symbols.Symbol{
		Name:     "Process",
		Kind:     "function",
		FilePath: "main.go",
		LineStart: 25,
		LineEnd:   30,
		Signature: "func Process(data []byte) error",
	}

	id1 := g.Add(sym1)
	id2 := g.Add(sym2)
	_ = g.Add(sym3)

	// Verify IDs are non-empty
	if id1 == "" || id2 == "" {
		t.Fatal("expected non-empty symbol IDs")
	}

	// FindByName should return both DoWork symbols
	results := g.FindByName("DoWork")
	if len(results) != 2 {
		t.Fatalf("expected 2 results for 'DoWork', got %d", len(results))
	}

	// FindByName should return one Process symbol
	results = g.FindByName("Process")
	if len(results) != 1 {
		t.Fatalf("expected 1 result for 'Process', got %d", len(results))
	}

	// FindByName for non-existent name should return empty
	results = g.FindByName("NonExistent")
	if len(results) != 0 {
		t.Fatalf("expected 0 results for 'NonExistent', got %d", len(results))
	}

	// Get by ID should return the correct symbol
	sym, ok := g.Get(id1)
	if !ok {
		t.Fatal("expected to find symbol by ID")
	}
	if sym.Name != "DoWork" || sym.FilePath != "main.go" {
		t.Fatalf("unexpected symbol: %+v", sym)
	}

	// All should return all 3 symbols
	all := g.All()
	if len(all) != 3 {
		t.Fatalf("expected 3 symbols in All(), got %d", len(all))
	}
}

func TestGraph_Edges(t *testing.T) {
	g := New()

	sym1 := symbols.Symbol{Name: "Caller", Kind: "function", FilePath: "a.go"}
	sym2 := symbols.Symbol{Name: "Callee", Kind: "function", FilePath: "b.go"}
	sym3 := symbols.Symbol{Name: "Helper", Kind: "function", FilePath: "c.go"}

	id1 := g.Add(sym1)
	id2 := g.Add(sym2)
	id3 := g.Add(sym3)

	g.AddEdge(id1, id2, "calls")
	g.AddEdge(id1, id3, "calls")
	g.AddEdge(id2, id3, "uses")

	// EdgesFrom id1 should return 2 edges
	fromEdges := g.EdgesFrom(id1)
	if len(fromEdges) != 2 {
		t.Fatalf("expected 2 edges from id1, got %d", len(fromEdges))
	}

	// EdgesFrom id2 should return 1 edge
	fromEdges = g.EdgesFrom(id2)
	if len(fromEdges) != 1 {
		t.Fatalf("expected 1 edge from id2, got %d", len(fromEdges))
	}
	if fromEdges[0].Relation != "uses" {
		t.Fatalf("expected relation 'uses', got '%s'", fromEdges[0].Relation)
	}

	// EdgesTo id3 should return 2 edges
	toEdges := g.EdgesTo(id3)
	if len(toEdges) != 2 {
		t.Fatalf("expected 2 edges to id3, got %d", len(toEdges))
	}

	// EdgesTo id1 should return 0 edges
	toEdges = g.EdgesTo(id1)
	if len(toEdges) != 0 {
		t.Fatalf("expected 0 edges to id1, got %d", len(toEdges))
	}

	// EdgesFrom for non-existent ID should return nil
	fromEdges = g.EdgesFrom("nonexistent")
	if fromEdges != nil {
		t.Fatalf("expected nil edges for nonexistent ID, got %v", fromEdges)
	}
}

func TestGraph_Clear(t *testing.T) {
	g := New()

	g.Add(symbols.Symbol{Name: "A", Kind: "function", FilePath: "a.go"})
	g.Add(symbols.Symbol{Name: "B", Kind: "function", FilePath: "b.go"})
	id3 := g.Add(symbols.Symbol{Name: "C", Kind: "function", FilePath: "c.go"})
	g.AddEdge(id3, id3, "calls")

	if len(g.All()) != 3 {
		t.Fatal("expected 3 symbols before clear")
	}

	g.Clear()

	if len(g.All()) != 0 {
		t.Fatalf("expected 0 symbols after clear, got %d", len(g.All()))
	}

	results := g.FindByName("A")
	if len(results) != 0 {
		t.Fatalf("expected 0 results after clear, got %d", len(results))
	}

	// Edges should also be cleared
	if len(g.edges) != 0 {
		t.Fatalf("expected 0 edges after clear, got %d", len(g.edges))
	}
}
