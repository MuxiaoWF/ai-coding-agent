package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFile_FullFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	err := os.WriteFile(path, []byte("line 1\nline 2\nline 3\n"), 0644)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	reader := NewFileReader()
	result, err := reader.ReadFile(path, 0, 0)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}

	expected := "line 1\nline 2\nline 3\n"
	if result.Content != expected {
		t.Errorf("content mismatch:\n  got:  %q\n  want: %q", result.Content, expected)
	}
	if result.TotalLines != 3 {
		t.Errorf("total_lines mismatch: got %d, want 3", result.TotalLines)
	}
}

func TestReadFile_LineRange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	err := os.WriteFile(path, []byte("line 1\nline 2\nline 3\n"), 0644)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	reader := NewFileReader()
	// start=1, end=3 (0-based, exclusive end) => lines 2 and 3
	result, err := reader.ReadFile(path, 1, 3)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}

	expected := "line 2\nline 3\n"
	if result.Content != expected {
		t.Errorf("content mismatch:\n  got:  %q\n  want: %q", result.Content, expected)
	}
	if result.TotalLines != 3 {
		t.Errorf("total_lines mismatch: got %d, want 3", result.TotalLines)
	}
}

func TestReadFile_FileNotFound(t *testing.T) {
	reader := NewFileReader()
	_, err := reader.ReadFile("/nonexistent/path/file.txt", 0, 0)
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}
