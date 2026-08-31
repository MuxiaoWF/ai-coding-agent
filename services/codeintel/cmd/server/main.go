package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"

	"ai-coding-agent/proto"
	astpkg "ai-coding-agent/services/codeintel/internal/ast"
	"ai-coding-agent/services/codeintel/internal/bm25"
	"ai-coding-agent/services/codeintel/internal/embeddings"
	"ai-coding-agent/services/codeintel/internal/graph"
	"ai-coding-agent/services/codeintel/internal/symbols"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

// server implements the CodeIntelService gRPC server.
type server struct {
	proto.UnimplementedCodeIntelServiceServer

	mu        sync.RWMutex
	indexed   map[string][]symbols.Symbol // filePath -> symbols
	parser    *astpkg.Parser
	extractor *symbols.Extractor
	symGraph  *graph.Graph
	bm25Idx   *bm25.Index
	embIdx    *embeddings.Index // nil if pgvector not available
}

func newServer(embIdx *embeddings.Index) *server {
	return &server{
		indexed:   make(map[string][]symbols.Symbol),
		parser:    astpkg.NewParser(),
		extractor: symbols.NewExtractor(),
		symGraph:  graph.New(),
		bm25Idx:   bm25.New(),
		embIdx:    embIdx,
	}
}

// IndexFile parses a file and stores extracted symbols (and their
// relationships) in memory.
func (s *server) IndexFile(ctx context.Context, req *proto.IndexFileRequest) (*proto.IndexFileResponse, error) {
	var syms []symbols.Symbol
	var rels []symbols.Relation

	switch req.Language {
	case "go":
		goAST, err := s.parser.ParseGo([]byte(req.Content))
		if err != nil {
			return &proto.IndexFileResponse{
				Success: false,
				Error:   fmt.Sprintf("failed to parse Go code: %v", err),
			}, nil
		}
		syms = s.extractor.ExtractGo(goAST, req.FilePath)
		rels = s.extractor.ExtractGoRelations(goAST, req.FilePath)

	case "python":
		mod, err := s.parser.ParsePython([]byte(req.Content))
		if err != nil {
			return &proto.IndexFileResponse{
				Success: false,
				Error:   fmt.Sprintf("failed to parse Python code: %v", err),
			}, nil
		}
		syms = s.extractor.ExtractPython(mod, req.FilePath)
		rels = s.extractor.ExtractPythonRelations(mod, req.FilePath, []byte(req.Content))

	default:
		return &proto.IndexFileResponse{
			Success: false,
			Error:   fmt.Sprintf("unsupported language: %s", req.Language),
		}, nil
	}

	// Store in index
	s.mu.Lock()
	s.indexed[req.FilePath] = syms

	// Add symbols to the graph, capturing their assigned IDs so that
	// name-based relations can be resolved into concrete edges.
	type symRef struct {
		id   graph.SymbolID
		file string
	}
	byName := make(map[string][]symRef, len(syms))
	for _, sym := range syms {
		id := s.symGraph.Add(sym)
		byName[sym.Name] = append(byName[sym.Name], symRef{id: id, file: sym.FilePath})
	}

	// Resolve relations to edges (same-file preferred, de-duplicated, no self-loops).
	resolve := func(name, preferFile string) (graph.SymbolID, bool) {
		refs := byName[name]
		if len(refs) == 0 {
			return "", false
		}
		for _, r := range refs {
			if r.file == preferFile {
				return r.id, true
			}
		}
		return refs[0].id, true // fall back to any symbol with this name
	}
	seen := make(map[string]bool)
	for _, rel := range rels {
		fromID, ok1 := resolve(rel.FromName, rel.ScopeFile)
		toID, ok2 := resolve(rel.ToName, rel.ScopeFile)
		if !ok1 || !ok2 || fromID == toID {
			continue
		}
		key := string(fromID) + "->" + string(toID) + ":" + rel.Rel
		if seen[key] {
			continue
		}
		seen[key] = true
		s.symGraph.AddEdge(fromID, toID, rel.Rel)
	}

	// Add file content to BM25 index
	s.bm25Idx.Add(bm25.Document{
		ID:       req.FilePath,
		Content:  req.Content,
		FilePath: req.FilePath,
		LineNum:  1,
	})

	s.mu.Unlock()

	// Convert to proto symbols
	protoSyms := make([]*proto.CodeSymbol, len(syms))
	for i, sym := range syms {
		protoSyms[i] = &proto.CodeSymbol{
			Name:        sym.Name,
			Kind:        sym.Kind,
			FilePath:    sym.FilePath,
			LineStart:   sym.LineStart,
			LineEnd:     sym.LineEnd,
			Signature:   sym.Signature,
			PackageName: sym.PackageName,
		}
	}

	return &proto.IndexFileResponse{
		Symbols: protoSyms,
		Success: true,
	}, nil
}

// FindSymbol searches the symbol graph for symbols by name.
func (s *server) FindSymbol(ctx context.Context, req *proto.FindSymbolRequest) (*proto.FindSymbolResponse, error) {
	syms := s.symGraph.FindByName(req.Name)

	var results []*proto.CodeSymbol
	for _, sym := range syms {
		// Optional: scope to project path
		if req.ProjectPath != "" && !strings.HasPrefix(sym.FilePath, req.ProjectPath) {
			continue
		}
		results = append(results, &proto.CodeSymbol{
			Name:        sym.Name,
			Kind:        sym.Kind,
			FilePath:    sym.FilePath,
			LineStart:   sym.LineStart,
			LineEnd:     sym.LineEnd,
			Signature:   sym.Signature,
			PackageName: sym.PackageName,
		})
	}

	return &proto.FindSymbolResponse{
		Symbols: results,
		Success: true,
	}, nil
}

// SearchCode performs a BM25-based search across indexed files.
func (s *server) SearchCode(ctx context.Context, req *proto.SearchCodeRequest) (*proto.SearchCodeResponse, error) {
	hits := s.bm25Idx.Search(req.Query, 20)

	var results []*proto.CodeSearchResult
	for _, hit := range hits {
		// Optional: scope to project path
		if req.ProjectPath != "" && !strings.HasPrefix(hit.FilePath, req.ProjectPath) {
			continue
		}
		// Optional: file glob filter (simple suffix check)
		if req.FileGlob != "" {
			glob := req.FileGlob
			if strings.HasPrefix(glob, "*") {
				suffix := glob[1:]
				if !strings.HasSuffix(hit.FilePath, suffix) {
					continue
				}
			}
		}

		results = append(results, &proto.CodeSearchResult{
			FilePath:    hit.FilePath,
			LineNumber:  int32(hit.LineNumber),
			LineContent: hit.LineContent,
			Score:       hit.Score,
		})
	}

	return &proto.SearchCodeResponse{
		Results: results,
		Success: true,
	}, nil
}

// SemanticSearch performs embedding-based similarity search.
func (s *server) SemanticSearch(ctx context.Context, req *proto.SemanticSearchRequest) (*proto.SemanticSearchResponse, error) {
	if s.embIdx == nil {
		return &proto.SemanticSearchResponse{
			Success: false,
			Error:   "embedding index not available (database not connected)",
		}, nil
	}

	topK := int(req.GetTopK())
	if topK <= 0 {
		topK = 10
	}

	// For now, use BM25 as a proxy for embedding generation.
	// In production, this would generate an embedding from the query using an embedding model,
	// then search pgvector. The BM25 results serve as a reasonable fallback.
	//
	// TODO: Integrate with Eino embedding model to generate query embeddings.
	// For now, return an error indicating embeddings require a query embedding model.
	return &proto.SemanticSearchResponse{
		Success: false,
		Error:   "semantic search requires embedding model integration (not yet configured)",
	}, nil
}

func main() {
	// Load .env file (ignore error if not present)
	_ = godotenv.Load()

	// Optional: connect to PostgreSQL for embedding index
	var embIdx *embeddings.Index
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://agent:agent123@localhost:5432/ai_coding_agent"
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Printf("WARNING: could not connect to database for embeddings: %v", err)
		log.Println("Semantic search will be unavailable")
	} else {
		embIdx = embeddings.New(pool)
		defer pool.Close()
		log.Println("Connected to PostgreSQL for embeddings")
	}

	lis, err := net.Listen("tcp", ":8082")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterCodeIntelServiceServer(s, newServer(embIdx))

	log.Println("Code Intel service listening on :8082")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
