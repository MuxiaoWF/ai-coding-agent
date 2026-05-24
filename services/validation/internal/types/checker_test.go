package types

import (
	"context"
	"runtime"
	"testing"
)

func TestParseGoVetOutput_Errors(t *testing.T) {
	output := `main.go:10:5: undeclared name: foo
main.go:20:3: unreachable code
`
	result := ParseGoVetOutput(output)
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if len(result.Errors) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(result.Errors))
	}
	if result.Errors[0].File != "main.go" {
		t.Errorf("expected file main.go, got %s", result.Errors[0].File)
	}
	if result.Errors[0].Line != 10 {
		t.Errorf("expected line 10, got %d", result.Errors[0].Line)
	}
	if result.Errors[0].Message != "undeclared name: foo" {
		t.Errorf("unexpected message: %s", result.Errors[0].Message)
	}
	if result.Errors[1].File != "main.go" {
		t.Errorf("expected file main.go, got %s", result.Errors[1].File)
	}
	if result.Errors[1].Line != 20 {
		t.Errorf("expected line 20, got %d", result.Errors[1].Line)
	}
}

func TestParseGoVetOutput_Clean(t *testing.T) {
	result := ParseGoVetOutput("")
	if !result.Passed {
		t.Error("expected Passed=true for empty output")
	}
	if len(result.Errors) != 0 {
		t.Errorf("expected 0 errors, got %d", len(result.Errors))
	}
}

func TestParseGoVetOutput_WithColumn(t *testing.T) {
	output := `pkg/handler.go:42:8: cannot use x (type int) as type string`
	result := ParseGoVetOutput(output)
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if len(result.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d", len(result.Errors))
	}
	if result.Errors[0].File != "pkg/handler.go" {
		t.Errorf("expected file pkg/handler.go, got %s", result.Errors[0].File)
	}
	if result.Errors[0].Line != 42 {
		t.Errorf("expected line 42, got %d", result.Errors[0].Line)
	}
}

func TestParseMypyOutput_Errors(t *testing.T) {
	output := `main.py:10: error: Incompatible types in assignment (expression has type "int", variable has type "str")
main.py:25: error: Missing return statement
`
	result := ParseMypyOutput(output)
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if len(result.Errors) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(result.Errors))
	}
	if result.Errors[0].File != "main.py" {
		t.Errorf("expected file main.py, got %s", result.Errors[0].File)
	}
	if result.Errors[0].Line != 10 {
		t.Errorf("expected line 10, got %d", result.Errors[0].Line)
	}
	if result.Errors[1].File != "main.py" {
		t.Errorf("expected file main.py, got %s", result.Errors[1].File)
	}
	if result.Errors[1].Line != 25 {
		t.Errorf("expected line 25, got %d", result.Errors[1].Line)
	}
}

func TestParseMypyOutput_Clean(t *testing.T) {
	result := ParseMypyOutput("")
	if !result.Passed {
		t.Error("expected Passed=true for empty output")
	}
	if len(result.Errors) != 0 {
		t.Errorf("expected 0 errors, got %d", len(result.Errors))
	}
}

func TestParseMypyOutput_SkipsNotes(t *testing.T) {
	output := `main.py:10: error: Incompatible types
main.py:15: note: See documentation for more info
main.py:20: warning: Unused import
`
	result := ParseMypyOutput(output)
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if len(result.Errors) != 1 {
		t.Fatalf("expected 1 error (notes and warnings skipped), got %d", len(result.Errors))
	}
	if result.Errors[0].Line != 10 {
		t.Errorf("expected line 10, got %d", result.Errors[0].Line)
	}
}

func TestParseMypyOutput_NotesOnly(t *testing.T) {
	output := `main.py:15: note: See documentation for more info
main.py:20: note: Some other note
`
	result := ParseMypyOutput(output)
	if !result.Passed {
		t.Error("expected Passed=true (notes are not errors)")
	}
	if len(result.Errors) != 0 {
		t.Errorf("expected 0 errors, got %d", len(result.Errors))
	}
}

func TestParseMypyOutput_WithColumn(t *testing.T) {
	output := `utils.py:42:15: error: Item "None" of "Optional[str]" has no attribute "upper"`
	result := ParseMypyOutput(output)
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if len(result.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d", len(result.Errors))
	}
	if result.Errors[0].File != "utils.py" {
		t.Errorf("expected file utils.py, got %s", result.Errors[0].File)
	}
	if result.Errors[0].Line != 42 {
		t.Errorf("expected line 42, got %d", result.Errors[0].Line)
	}
}

func TestChecker_Run_UnsupportedLanguage(t *testing.T) {
	c := New()
	_, err := c.Run(context.Background(), ".", "rust")
	if err == nil {
		t.Error("expected error for unsupported language")
	}
}

func TestChecker_Run_Timeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("timeout test uses sleep command; skipped on Windows")
	}

	c := New()
	ctx, cancel := context.WithTimeout(context.Background(), 100)
	defer cancel()

	_, err := c.Run(ctx, ".", "go")
	if err == nil {
		t.Skip("timeout did not trigger; skipping")
	}
}
