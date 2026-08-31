// Command evalgraph measures the real symbol-extraction and symbol-graph
// capabilities of the codeintel service using its own in-process packages.
//
// It does NOT use any network, LLM, or external binary — every number it
// reports is produced by the project's actual extraction/relation/graph code.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"ai-coding-agent/services/codeintel/internal/ast"
	"ai-coding-agent/services/codeintel/internal/graph"
	"ai-coding-agent/services/codeintel/internal/symbols"
)

const goSample = `package sample

import (
	"fmt"
	"net/http"
)

type Server struct {
	addr string
}

func NewServer(addr string) *Server {
	return &Server{addr: addr}
}

func (s *Server) Start() {
	fmt.Println("listening on", s.addr)
	http.HandleFunc("/", s.handler)
}

func (s *Server) handler(w http.ResponseWriter, r *http.Request) {
	helper(r.URL.Path)
}

func helper(name string) string {
	return name
}

func main() {
	s := NewServer(":8080")
	s.Start()
}
`

const pySample = `import os

class UserManager:
    def __init__(self, path):
        self.path = path

    def create_user(self, name):
        load = os.getenv("HOME")
        return self._store(name, load)

    def _store(self, name, load):
        return OrderedDict(name=name, load=load)
`

func main() {
	ex := symbols.NewExtractor()
	p := ast.NewParser()

	fmt.Println("## CodeIntel 符号图评测（真实代码路径）")
	fmt.Println()

	// ---- Go: symbols + relations + graph edges ----
	goAST, err := p.ParseGo([]byte(goSample))
	if err != nil {
		fatal("parse go sample: %v", err)
	}
	goSyms := ex.ExtractGo(goAST, "sample.go")
	goRels := ex.ExtractGoRelations(goAST, "sample.go")

	goEdgeKinds := countEdges(buildGraph(goSyms, goRels))
	goSymKinds := countSymKinds(goSyms)

	// ---- Python: symbols + relations ----
	pyMod, err := p.ParsePython([]byte(pySample))
	if err != nil {
		fatal("parse python sample: %v", err)
	}
	pySyms := ex.ExtractPython(pyMod, "sample.py")
	pyRels := ex.ExtractPythonRelations(pyMod, "sample.py", []byte(pySample))
	pyEdgeKinds := countEdges(buildGraph(pySyms, pyRels))

	// ---- Throughput micro-benchmark on a synthetic file ----
	big := genSyntheticGo(300)
	t0 := time.Now()
	bigAST, err := p.ParseGo([]byte(big))
	if err != nil {
		fatal("parse synthetic: %v", err)
	}
	bigSyms := ex.ExtractGo(bigAST, "bench.go")
	bigRels := ex.ExtractGoRelations(bigAST, "bench.go")
	buildGraph(bigSyms, bigRels)
	elapsed := time.Since(t0)
	lines := strings.Count(big, "\n") + 1
	symsPerSec := float64(len(bigSyms)) / elapsed.Seconds()

	fmt.Printf("- 示例 Go 文件：提取符号 **%d** 个，构建关系边 **%d** 条\n", len(goSyms), totalEdges(goEdgeKinds))
	fmt.Printf("  - 符号种类：%v\n", goSymKinds)
	fmt.Printf("  - 关系边种类：%v\n", goEdgeKinds)
	fmt.Printf("- 示例 Python 文件：提取符号 **%d** 个，构建关系边 **%d** 条\n", len(pySyms), totalEdges(pyEdgeKinds))
	fmt.Printf("- 吞吐基准（合成 %d 行 Go，%d 符号）：耗时 **%.1f ms**，约 **%.0f 符号/秒**（单机基准）\n", lines, len(bigSyms), float64(elapsed.Milliseconds()), symsPerSec)
	fmt.Println()

	report := map[string]any{
		"module": "codeintel",
		"go": map[string]any{
			"symbols":        len(goSyms),
			"symbol_kinds":   goSymKinds,
			"edges":          totalEdges(goEdgeKinds),
			"edge_kinds":     goEdgeKinds,
			"relation_types": []string{"calls", "imports", "defines", "uses"},
		},
		"python": map[string]any{
			"symbols": len(pySyms),
			"edges":   totalEdges(pyEdgeKinds),
		},
		"benchmark": map[string]any{
			"synthetic_lines": lines,
			"symbols":         len(bigSyms),
			"edges":           totalEdges(countEdges(buildGraph(bigSyms, bigRels))),
			"elapsed_ms":      elapsed.Milliseconds(),
			"symbols_per_sec": int(symsPerSec),
			"hardware":        "single-node (local dev machine)",
		},
	}
	printJSON(report)
}

// ---- helpers ----

func buildGraph(syms []symbols.Symbol, rels []symbols.Relation) *graph.Graph {
	g := graph.New()
	type symRef struct {
		id   graph.SymbolID
		file string
	}
	byName := make(map[string][]symRef, len(syms))
	for _, sym := range syms {
		id := g.Add(sym)
		byName[sym.Name] = append(byName[sym.Name], symRef{id: id, file: sym.FilePath})
	}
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
		return refs[0].id, true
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
		g.AddEdge(fromID, toID, rel.Rel)
	}
	return g
}

func countEdges(g *graph.Graph) map[string]int {
	kinds := map[string]int{}
	for _, e := range g.AllEdges() {
		kinds[e.Relation]++
	}
	return kinds
}

func totalEdges(kinds map[string]int) int {
	t := 0
	for _, v := range kinds {
		t += v
	}
	return t
}

func countSymKinds(syms []symbols.Symbol) map[string]int {
	kinds := map[string]int{}
	for _, s := range syms {
		kinds[s.Kind]++
	}
	return kinds
}

func genSyntheticGo(n int) string {
	var b strings.Builder
	b.WriteString("package bench\n\nimport \"fmt\"\n\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "func Fn%d(x int) int {\n\tfmt.Println(x)\n\treturn x + %d\n}\n\n", i, i%7)
	}
	return b.String()
}

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println("```json")
	fmt.Println(string(b))
	fmt.Println("```")
}

func fatal(format string, args ...any) {
	fmt.Printf("FATAL: "+format+"\n", args...)
	panic("eval failed")
}
