package ast

import (
	"fmt"
	"regexp"
	"strings"
)

// PythonDef represents a definition found in Python source code.
type PythonDef struct {
	Name      string
	Kind      string // "function", "type", "import"
	LineStart int    // 1-based
	LineEnd   int
	Signature string
}

// PythonModule represents parsed Python source with extracted definitions.
type PythonModule struct {
	PackageName string
	Defs        []PythonDef
}

var (
	reFuncDef  = regexp.MustCompile(`^(\s*)def\s+(\w+)\s*\(([^)]*)\)\s*(?:->\s*\w+\s*)?:`)
	reClassDef = regexp.MustCompile(`^(\s*)class\s+(\w+)\s*(?:\([^)]*\))?\s*:`)
	reImport   = regexp.MustCompile(`^import\s+(.+)`)
	reFromImp  = regexp.MustCompile(`^from\s+(\S+)\s+import\s+(.+)`)
)

// parsePythonContent performs regex-based parsing of Python source code.
func parsePythonContent(content []byte) (*PythonModule, error) {
	mod := &PythonModule{}
	lines := strings.Split(string(content), "\n")

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		lineNum := i + 1 // 1-based

		// Function definitions
		if m := reFuncDef.FindStringSubmatch(line); m != nil {
			name := m[2]
			params := m[3]
			sig := fmt.Sprintf("def %s(%s)", name, params)
			end := findBlockEnd(lines, i, countLeadingSpaces(line))
			mod.Defs = append(mod.Defs, PythonDef{
				Name:      name,
				Kind:      "function",
				LineStart: lineNum,
				LineEnd:   end,
				Signature: sig,
			})
		}

		// Class definitions
		if m := reClassDef.FindStringSubmatch(line); m != nil {
			name := m[2]
			end := findBlockEnd(lines, i, countLeadingSpaces(line))
			mod.Defs = append(mod.Defs, PythonDef{
				Name:      name,
				Kind:      "type",
				LineStart: lineNum,
				LineEnd:   end,
				Signature: fmt.Sprintf("class %s", name),
			})
		}

		// Import statements
		if m := reImport.FindStringSubmatch(line); m != nil {
			mod.Defs = append(mod.Defs, PythonDef{
				Name:      strings.TrimSpace(m[1]),
				Kind:      "import",
				LineStart: lineNum,
				LineEnd:   lineNum,
				Signature: strings.TrimSpace(line),
			})
		}
		if m := reFromImp.FindStringSubmatch(line); m != nil {
			mod.Defs = append(mod.Defs, PythonDef{
				Name:      strings.TrimSpace(m[2]),
				Kind:      "import",
				LineStart: lineNum,
				LineEnd:   lineNum,
				Signature: strings.TrimSpace(line),
			})
		}
	}

	return mod, nil
}

// countLeadingSpaces returns the number of leading spaces in a line.
func countLeadingSpaces(line string) int {
	count := 0
	for _, ch := range line {
		if ch == ' ' || ch == '\t' {
			count++
		} else {
			break
		}
	}
	return count
}

// findBlockEnd finds the last line of an indented block starting at startIdx.
// Returns the 1-based line number of the last line in the block.
func findBlockEnd(lines []string, startIdx, baseIndent int) int {
	endLine := startIdx + 1 // 1-based, at least the start line
	for j := startIdx + 1; j < len(lines); j++ {
		line := lines[j]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			endLine = j + 1
			continue
		}
		indent := countLeadingSpaces(line)
		if indent <= baseIndent {
			break
		}
		endLine = j + 1
	}
	return endLine
}
