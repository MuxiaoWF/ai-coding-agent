package symbols

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	astpkg "ai-coding-agent/services/codeintel/internal/ast"
)

// Symbol represents an extracted code symbol.
type Symbol struct {
	Name        string
	Kind        string // "function", "type", "variable", "constant", "import", "method"
	FilePath    string
	LineStart   int32 // 1-based
	LineEnd     int32
	Signature   string
	PackageName string
}

// Extractor extracts symbols from parsed ASTs.
type Extractor struct{}

// NewExtractor creates a new Extractor instance.
func NewExtractor() *Extractor {
	return &Extractor{}
}

// funcDeclName returns the graph symbol name for a Go function/method
// declaration, matching the naming used when the symbol node is created.
// A method on type T is named "(T).Method"; a plain function is "Method".
func funcDeclName(fn *ast.FuncDecl) string {
	name := fn.Name.Name
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		return fmt.Sprintf("(%s).%s", extractReceiverType(fn.Recv.List[0].Type), name)
	}
	return name
}

// ExtractGo extracts symbols from a parsed Go AST.
func (e *Extractor) ExtractGo(goAST *astpkg.GoAST, filePath string) []Symbol {
	if goAST == nil || goAST.File == nil {
		return nil
	}

	var symbols []Symbol
	pkgName := goAST.File.Name.Name

	for _, decl := range goAST.File.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			sym := e.extractGoFunc(d, goAST.FileSet, filePath, pkgName)
			symbols = append(symbols, sym)
		case *ast.GenDecl:
			syms := e.extractGoGenDecl(d, goAST.FileSet, filePath, pkgName)
			symbols = append(symbols, syms...)
		}
	}

	return symbols
}

// ExtractPython extracts symbols from a parsed Python module.
func (e *Extractor) ExtractPython(mod *astpkg.PythonModule, filePath string) []Symbol {
	if mod == nil {
		return nil
	}

	var symbols []Symbol
	for _, def := range mod.Defs {
		sym := Symbol{
			Name:      def.Name,
			Kind:      def.Kind,
			FilePath:  filePath,
			LineStart: int32(def.LineStart),
			LineEnd:   int32(def.LineEnd),
			Signature: def.Signature,
		}
		symbols = append(symbols, sym)
	}
	return symbols
}

// extractGoFunc extracts a symbol from a Go function declaration.
func (e *Extractor) extractGoFunc(fn *ast.FuncDecl, fset *token.FileSet, filePath, pkgName string) Symbol {
	start := fset.Position(fn.Pos())
	end := fset.Position(fn.End())

	kind := "function"
	signature := buildFuncSignature(fn)
	name := funcDeclName(fn)

	// If it has a receiver, it's a method
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		kind = "method"
		recvType := extractReceiverType(fn.Recv.List[0].Type)
		signature = buildMethodSignature(fn, recvType)
	}

	return Symbol{
		Name:        name,
		Kind:        kind,
		FilePath:    filePath,
		LineStart:   int32(start.Line),
		LineEnd:     int32(end.Line),
		Signature:   signature,
		PackageName: pkgName,
	}
}

// extractGoGenDecl extracts symbols from a Go general declaration (var, const, type, import).
func (e *Extractor) extractGoGenDecl(gd *ast.GenDecl, fset *token.FileSet, filePath, pkgName string) []Symbol {
	var symbols []Symbol

	start := fset.Position(gd.Pos())
	end := fset.Position(gd.End())

	switch gd.Tok {
	case token.TYPE:
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			symbols = append(symbols, Symbol{
				Name:        ts.Name.Name,
				Kind:        "type",
				FilePath:    filePath,
				LineStart:   int32(start.Line),
				LineEnd:     int32(end.Line),
				Signature:   fmt.Sprintf("type %s", ts.Name.Name),
				PackageName: pkgName,
			})
		}
	case token.VAR:
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range vs.Names {
				symbols = append(symbols, Symbol{
					Name:        name.Name,
					Kind:        "variable",
					FilePath:    filePath,
					LineStart:   int32(start.Line),
					LineEnd:     int32(end.Line),
					Signature:   fmt.Sprintf("var %s", name.Name),
					PackageName: pkgName,
				})
			}
		}
	case token.CONST:
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range vs.Names {
				symbols = append(symbols, Symbol{
					Name:        name.Name,
					Kind:        "constant",
					FilePath:    filePath,
					LineStart:   int32(start.Line),
					LineEnd:     int32(end.Line),
					Signature:   fmt.Sprintf("const %s", name.Name),
					PackageName: pkgName,
				})
			}
		}
	case token.IMPORT:
		for _, spec := range gd.Specs {
			is, ok := spec.(*ast.ImportSpec)
			if !ok {
				continue
			}
			importPath := strings.Trim(is.Path.Value, "\"")
			name := importPath
			if is.Name != nil {
				name = is.Name.Name
			}
			symbols = append(symbols, Symbol{
				Name:        name,
				Kind:        "import",
				FilePath:    filePath,
				LineStart:   int32(start.Line),
				LineEnd:     int32(end.Line),
				Signature:   fmt.Sprintf("import %s", is.Path.Value),
				PackageName: pkgName,
			})
		}
	}

	return symbols
}

// buildFuncSignature builds a string signature for a function declaration.
func buildFuncSignature(fn *ast.FuncDecl) string {
	var b strings.Builder
	b.WriteString("func ")
	b.WriteString(fn.Name.Name)
	b.WriteString("(")
	writeFieldList(&b, fn.Type.Params)
	b.WriteString(")")
	if fn.Type.Results != nil && len(fn.Type.Results.List) > 0 {
		b.WriteString(" ")
		writeFieldList(&b, fn.Type.Results)
	}
	return b.String()
}

// buildMethodSignature builds a string signature for a method declaration.
func buildMethodSignature(fn *ast.FuncDecl, recvType string) string {
	var b strings.Builder
	b.WriteString("func (")
	b.WriteString(recvType)
	b.WriteString(") ")
	b.WriteString(fn.Name.Name)
	b.WriteString("(")
	writeFieldList(&b, fn.Type.Params)
	b.WriteString(")")
	if fn.Type.Results != nil && len(fn.Type.Results.List) > 0 {
		b.WriteString(" ")
		writeFieldList(&b, fn.Type.Results)
	}
	return b.String()
}

// writeFieldList writes a Go AST field list to a string builder.
func writeFieldList(b *strings.Builder, fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for i, field := range fl.List {
		if i > 0 {
			b.WriteString(", ")
		}
		if field.Names != nil {
			for j, name := range field.Names {
				if j > 0 {
					b.WriteString(", ")
				}
				b.WriteString(name.Name)
			}
			b.WriteString(" ")
		}
		b.WriteString(exprToString(field.Type))
	}
}

// extractReceiverType extracts the type name from a receiver type expression.
func extractReceiverType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + extractReceiverType(t.X)
	case *ast.IndexExpr:
		return extractReceiverType(t.X) + "[T]"
	default:
		return "T"
	}
}

// exprToString converts a Go AST expression to its string representation.
func exprToString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return exprToString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + exprToString(t.X)
	case *ast.ArrayType:
		return "[]" + exprToString(t.Elt)
	case *ast.MapType:
		return "map[" + exprToString(t.Key) + "]" + exprToString(t.Value)
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.FuncType:
		return "func"
	case *ast.ChanType:
		return "chan " + exprToString(t.Value)
	default:
		return "any"
	}
}
