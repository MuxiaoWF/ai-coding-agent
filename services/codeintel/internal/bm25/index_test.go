package bm25

import (
	"testing"
)

func TestIndex_AddAndSearch(t *testing.T) {
	idx := New()

	idx.Add(Document{
		ID:       "file1.go",
		Content:  "func handleRequest(w http.ResponseWriter, r *http.Request) { }",
		FilePath: "server/handler.go",
		LineNum:  10,
	})
	idx.Add(Document{
		ID:       "file2.go",
		Content:  "func processData(data []byte) error { return nil }",
		FilePath: "processor/main.go",
		LineNum:  1,
	})
	idx.Add(Document{
		ID:       "file3.py",
		Content:  "def handle_request(request): pass",
		FilePath: "app/views.py",
		LineNum:  5,
	})

	// Search for "handleRequest" should find file1
	results := idx.Search("handleRequest", 10)
	if len(results) == 0 {
		t.Fatal("expected at least 1 result for 'handleRequest'")
	}
	found := false
	for _, r := range results {
		if r.FilePath == "server/handler.go" {
			found = true
			if r.Score <= 0 {
				t.Fatal("expected positive score")
			}
		}
	}
	if !found {
		t.Fatal("expected to find server/handler.go in results")
	}

	// Search for "processData" should find file2
	results = idx.Search("processData", 10)
	if len(results) == 0 {
		t.Fatal("expected at least 1 result for 'processData'")
	}
	if results[0].FilePath != "processor/main.go" {
		t.Fatalf("expected processor/main.go as top result, got %s", results[0].FilePath)
	}

	// Search for non-existent term should return empty
	results = idx.Search("nonexistentterm", 10)
	if len(results) != 0 {
		t.Fatalf("expected 0 results for 'nonexistentterm', got %d", len(results))
	}
}

func TestIndex_Relevance(t *testing.T) {
	idx := New()

	// Doc with "error" appearing many times should rank higher
	idx.Add(Document{
		ID:       "error_handler.go",
		Content:  "error error error error error handler for error processing error logs",
		FilePath: "error_handler.go",
		LineNum:  1,
	})
	idx.Add(Document{
		ID:       "utils.go",
		Content:  "helper utility functions for string manipulation and parsing",
		FilePath: "utils.go",
		LineNum:  1,
	})
	idx.Add(Document{
		ID:       "config.go",
		Content:  "configuration settings with error codes and default values",
		FilePath: "config.go",
		LineNum:  1,
	})

	results := idx.Search("error", 10)
	if len(results) < 2 {
		t.Fatalf("expected at least 2 results for 'error', got %d", len(results))
	}

	// error_handler.go should be first (highest term frequency)
	if results[0].FilePath != "error_handler.go" {
		t.Fatalf("expected error_handler.go as top result, got %s (score=%f)", results[0].FilePath, results[0].Score)
	}

	// Scores should be in descending order
	for i := 1; i < len(results); i++ {
		if results[i].Score > results[i-1].Score {
			t.Fatalf("results not sorted by score: result[%d]=%f > result[%d]=%f",
				i, results[i].Score, i-1, results[i-1].Score)
		}
	}
}

func TestIndex_Remove(t *testing.T) {
	idx := New()

	idx.Add(Document{
		ID:       "doc1.go",
		Content:  "func alpha() string { return \"hello\" }",
		FilePath: "alpha.go",
		LineNum:  1,
	})
	idx.Add(Document{
		ID:       "doc2.go",
		Content:  "func beta() int { return 42 }",
		FilePath: "beta.go",
		LineNum:  1,
	})
	idx.Add(Document{
		ID:       "doc3.go",
		Content:  "func gamma() bool { return true }",
		FilePath: "gamma.go",
		LineNum:  1,
	})

	// Verify doc1 appears in results
	results := idx.Search("alpha", 10)
	if len(results) != 1 || results[0].FilePath != "alpha.go" {
		t.Fatalf("expected alpha.go in results before removal, got %v", results)
	}

	// Remove doc1
	idx.Remove("doc1.go")

	// Verify doc1 no longer appears
	results = idx.Search("alpha", 10)
	if len(results) != 0 {
		t.Fatalf("expected 0 results for 'alpha' after removal, got %d", len(results))
	}

	// Other docs should still be searchable
	results = idx.Search("beta", 10)
	if len(results) != 1 || results[0].FilePath != "beta.go" {
		t.Fatalf("expected beta.go in results, got %v", results)
	}

	// Removing non-existent ID should be a no-op
	idx.Remove("nonexistent")

	// Removing already-removed ID should be a no-op
	idx.Remove("doc1.go")
}
