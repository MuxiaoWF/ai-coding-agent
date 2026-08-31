package symbols

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"

	astpkg "ai-coding-agent/services/codeintel/internal/ast"
)

// Relation describes a directed relationship between two symbols, identified by
// their names. It is produced during symbol extraction and later resolved into
// concrete graph edges (SymbolID -> SymbolID) once every symbol has been added
// to the graph and assigned an ID.
//
// The four relation kinds mirror the edges declared on graph.Edge:
//   - calls:   symbol A calls symbol B (a function/method invocation)
//   - uses:    symbol A references a type/var/const B
//   - imports: symbol A references an imported package B (pkg.X)
//   - defines: a type A defines method B (method is declared on the type)
type Relation struct {
	// FromName is the name of the enclosing/defining symbol (e.g. a function or type).
	FromName string
	// ToName is the name of the referenced symbol (function, type, var, const or import).
	ToName string
	// Rel is one of: "calls", "uses", "imports", "defines".
	Rel string
	// ScopeFile is the file both symbols are resolved within first (same-file preferred).
	ScopeFile string
}

// ExtractGoRelations mines symbol relationships from a parsed Go AST.
//
// It walks each function/method body and produces directed edges for:
//   - calls:   a function/method calls another function/method
//   - uses:    a function/method references a same-file type/var/const
//   - imports: a function/method references an imported package (pkg.X)
//   - defines: a type defines one of its methods
//
// Resolution to concrete graph nodes happens later in the Code Intel service,
// so this method only emits name-based relations (best effort).
func (e *Extractor) ExtractGoRelations(goAST *astpkg.GoAST, filePath string) []Relation {
	if goAST == nil || goAST.File == nil {
		return nil
	}

	imports := collectGoImportNames(goAST.File)
	declared := collectGoDeclaredNames(goAST.File) // type/var/const only (excludes functions)

	var rels []Relation
	for _, decl := range goAST.File.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		from := funcDeclName(fn)

		// defines: a type defines its method.
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			recvBase := strings.TrimPrefix(extractReceiverType(fn.Recv.List[0].Type), "*")
			rels = append(rels, Relation{
				FromName:  recvBase,
				ToName:    from,
				Rel:       "defines",
				ScopeFile: filePath,
			})
		}

		if fn.Body == nil {
			continue
		}

		callTargets := map[string]bool{} // names used as call targets
		identRefs := map[string]bool{}   // all identifier references inside the body
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				switch fun := x.Fun.(type) {
				case *ast.Ident:
					// local call: foo()
					callTargets[fun.Name] = true
				case *ast.SelectorExpr:
					if id, ok := fun.X.(*ast.Ident); ok {
						if imports[id.Name] {
							// pkg.Func(): the function uses the imported package.
							rels = append(rels, Relation{from, id.Name, "imports", filePath})
						} else {
							// obj.Method(): best-effort local call.
							callTargets[fun.Sel.Name] = true
						}
					}
				}
			case *ast.Ident:
				if x.Name != from && x.Name != "_" {
					identRefs[x.Name] = true
				}
			}
			return true
		})

		// uses: references to same-file declared type/var/const (not call targets).
		for name := range identRefs {
			if callTargets[name] {
				continue
			}
			if declared[name] {
				rels = append(rels, Relation{from, name, "uses", filePath})
			}
		}

		// calls: every call target (resolver filters out non-existent symbols).
		for name := range callTargets {
			rels = append(rels, Relation{from, name, "calls", filePath})
		}
	}

	return rels
}

// ExtractPythonRelations mines symbol relationships from a parsed Python module.
//
// Because the Python parser is regex-based, only function-body relationships are
// extracted (best effort):
//   - calls:   a function calls another callable name(...)
//   - imports: a function references an imported module (mod.X)
func (e *Extractor) ExtractPythonRelations(mod *astpkg.PythonModule, filePath string, content []byte) []Relation {
	if mod == nil {
		return nil
	}

	// Collect imported module/symbol names so we can detect `mod.X` usage.
	imports := map[string]bool{}
	for _, d := range mod.Defs {
		if d.Kind == "import" {
			imports[d.Name] = true
		}
	}

	// A call name must not be immediately preceded by a word char or dot
	// (so attribute access `obj.foo()` is not treated as a bare call to `foo`).
	reCall := regexp.MustCompile(`(?:^|[^.\w])([A-Za-z_]\w*)\s*\(`)
	reAttr := regexp.MustCompile(`([A-Za-z_]\w*)\.`)

	pyKeywords := map[string]bool{
		"if": true, "for": true, "while": true, "return": true, "elif": true,
		"else": true, "def": true, "class": true, "try": true, "except": true,
		"with": true, "assert": true, "del": true, "yield": true, "raise": true,
		"in": true, "not": true, "and": true, "or": true, "is": true,
		"lambda": true, "await": true, "pass": true, "break": true, "continue": true,
	}

	lines := strings.Split(string(content), "\n")

	var rels []Relation
	for _, fn := range mod.Defs {
		if fn.Kind != "function" {
			continue
		}
		from := fn.Name

		start := fn.LineStart - 1 // 1-based -> 0-based
		end := fn.LineEnd
		if start < 0 {
			start = 0
		}
		if end > len(lines) {
			end = len(lines)
		}

		for i := start; i < end; i++ {
			line := lines[i]
			for _, m := range reCall.FindAllStringSubmatch(line, -1) {
				c := m[1]
				if pyKeywords[c] || c == from {
					continue
				}
				rels = append(rels, Relation{from, c, "calls", filePath})
			}
			for _, m := range reAttr.FindAllStringSubmatch(line, -1) {
				modName := m[1]
				if imports[modName] {
					rels = append(rels, Relation{from, modName, "imports", filePath})
				}
			}
		}
	}

	return rels
}

// collectGoImportNames returns the set of identifiers used to reference each
// imported package (explicit alias if present, otherwise the last path segment).
func collectGoImportNames(file *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		base := path
		if idx := strings.LastIndex(path, "/"); idx >= 0 {
			base = path[idx+1:]
		}
		name := base
		if imp.Name != nil {
			name = imp.Name.Name
		}
		names[name] = true
	}
	return names
}

// collectGoDeclaredNames returns the set of same-file type/var/const names
// (functions/methods are excluded to keep "uses" edges about data, not calls).
func collectGoDeclaredNames(file *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		switch gd.Tok {
		case token.TYPE, token.VAR, token.CONST:
			for _, spec := range gd.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					names[s.Name.Name] = true
				case *ast.ValueSpec:
					for _, n := range s.Names {
						names[n.Name] = true
					}
				}
			}
		}
	}
	return names
}
