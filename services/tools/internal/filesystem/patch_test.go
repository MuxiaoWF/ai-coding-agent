package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPatchFile_ApplyDiff(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")

	original := "line 1\nline 2\nline 3\n"
	err := os.WriteFile(path, []byte(original), 0644)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	diff := `@@ -1,3 +1,3 @@
 line 1
-line 2
+line 2 modified
 line 3
`

	patcher := NewFilePatcher()
	err = patcher.PatchFile(path, diff)
	if err != nil {
		t.Fatalf("PatchFile returned error: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read patched file: %v", err)
	}

	expected := "line 1\nline 2 modified\nline 3\n"
	if string(content) != expected {
		t.Errorf("content mismatch:\n  got:  %q\n  want: %q", string(content), expected)
	}
}

func TestPatchFile_InvalidDiff(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")

	err := os.WriteFile(path, []byte("line 1\n"), 0644)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	patcher := NewFilePatcher()
	err = patcher.PatchFile(path, "not a valid diff")
	if err == nil {
		t.Error("expected error for invalid diff, got nil")
	}
}
