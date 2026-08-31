package graph

import (
	"fmt"
	"sync"

	"ai-coding-agent/services/codeintel/internal/symbols"
)

// SymbolID uniquely identifies a symbol in the graph.
type SymbolID string

// Edge represents a relationship between two symbols.
type Edge struct {
	From     SymbolID
	To       SymbolID
	Relation string // "calls", "imports", "defines", "uses"
}

// Graph is an in-memory symbol graph.
type Graph struct {
	mu      sync.RWMutex
	symbols map[SymbolID]symbols.Symbol
	edges   []Edge
	byName  map[string][]SymbolID // name -> symbol IDs
	nextID  int64
}

// New creates a new empty Graph.
func New() *Graph {
	return &Graph{
		symbols: make(map[SymbolID]symbols.Symbol),
		byName:  make(map[string][]SymbolID),
	}
}

// Add adds a symbol to the graph and returns its ID.
func (g *Graph) Add(sym symbols.Symbol) SymbolID {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.nextID++
	id := SymbolID(fmt.Sprintf("sym_%d", g.nextID))

	g.symbols[id] = sym
	g.byName[sym.Name] = append(g.byName[sym.Name], id)

	return id
}

// AddEdge adds a directed relationship between two symbols.
func (g *Graph) AddEdge(from, to SymbolID, relation string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.edges = append(g.edges, Edge{From: from, To: to, Relation: relation})
}

// FindByName returns all symbols with the given name.
func (g *Graph) FindByName(name string) []symbols.Symbol {
	g.mu.RLock()
	defer g.mu.RUnlock()

	ids := g.byName[name]
	result := make([]symbols.Symbol, 0, len(ids))
	for _, id := range ids {
		if sym, ok := g.symbols[id]; ok {
			result = append(result, sym)
		}
	}
	return result
}

// Get returns a symbol by its ID.
func (g *Graph) Get(id SymbolID) (symbols.Symbol, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	sym, ok := g.symbols[id]
	return sym, ok
}

// EdgesFrom returns all edges originating from the given symbol.
func (g *Graph) EdgesFrom(id SymbolID) []Edge {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var result []Edge
	for _, e := range g.edges {
		if e.From == id {
			result = append(result, e)
		}
	}
	return result
}

// EdgesTo returns all edges pointing to the given symbol.
func (g *Graph) EdgesTo(id SymbolID) []Edge {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var result []Edge
	for _, e := range g.edges {
		if e.To == id {
			result = append(result, e)
		}
	}
	return result
}

// All returns all symbols in the graph.
func (g *Graph) All() []symbols.Symbol {
	g.mu.RLock()
	defer g.mu.RUnlock()

	result := make([]symbols.Symbol, 0, len(g.symbols))
	for _, sym := range g.symbols {
		result = append(result, sym)
	}
	return result
}

// AllEdges returns every relationship edge in the graph.
func (g *Graph) AllEdges() []Edge {
	g.mu.RLock()
	defer g.mu.RUnlock()

	edges := make([]Edge, len(g.edges))
	copy(edges, g.edges)
	return edges
}

// Clear removes all symbols and edges from the graph.
func (g *Graph) Clear() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.symbols = make(map[SymbolID]symbols.Symbol)
	g.edges = nil
	g.byName = make(map[string][]SymbolID)
	g.nextID = 0
}
