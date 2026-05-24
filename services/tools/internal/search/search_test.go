package search

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSearchFiles_FindsMatches(t *testing.T) {
	dir := t.TempDir()

	// Create main.go with func declarations
	mainContent := `package main

func main() {
	fmt.Println("hello")
}
`
	err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainContent), 0644)
	if err != nil {
		t.Fatalf("failed to create main.go: %v", err)
	}

	// Create util.go with func declarations
	utilContent := `package main

func helper() string {
	return "help"
}
`
	err = os.WriteFile(filepath.Join(dir, "util.go"), []byte(utilContent), 0644)
	if err != nil {
		t.Fatalf("failed to create util.go: %v", err)
	}

	// Create a non-.go file that should be ignored by glob
	err = os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("func not matched"), 0644)
	if err != nil {
		t.Fatalf("failed to create readme.txt: %v", err)
	}

	searcher := NewSearcher()
	results, err := searcher.SearchFiles(dir, `func\s+\w+`, "*.go")
	if err != nil {
		t.Fatalf("SearchFiles returned error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
		for i, r := range results {
			t.Logf("  result[%d]: %s:%d: %s", i, r.FilePath, r.LineNumber, r.LineContent)
		}
	}
}

func TestSearchFiles_NoMatches(t *testing.T) {
	dir := t.TempDir()

	err := os.WriteFile(filepath.Join(dir, "hello.go"), []byte("package main\n"), 0644)
	if err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	searcher := NewSearcher()
	results, err := searcher.SearchFiles(dir, "nonexistent", "*.go")
	if err != nil {
		t.Fatalf("SearchFiles returned error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestSearchFiles_InvalidRegex(t *testing.T) {
	dir := t.TempDir()

	searcher := NewSearcher()
	_, err := searcher.SearchFiles(dir, "[invalid", "*.go")
	if err == nil {
		t.Error("expected error for invalid regex, got nil")
	}
}
