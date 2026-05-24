package lint

import (
	"testing"
)

func TestParseGoLint_SingleResult(t *testing.T) {
	output := `main.go:10:5: unused variable 'x' (unused)
`
	results := parseGoLint(output)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	r := results[0]
	if r.File != "main.go" {
		t.Errorf("expected File=main.go, got %s", r.File)
	}
	if r.Line != 10 {
		t.Errorf("expected Line=10, got %d", r.Line)
	}
	if r.Column != 5 {
		t.Errorf("expected Column=5, got %d", r.Column)
	}
	if r.Message != "unused variable 'x'" {
		t.Errorf("expected Message=\"unused variable 'x'\", got %q", r.Message)
	}
	if r.Rule != "unused" {
		t.Errorf("expected Rule=unused, got %s", r.Rule)
	}
	if r.Severity != "error" {
		t.Errorf("expected Severity=error, got %s", r.Severity)
	}
}

func TestParseGoLint_MultipleResults(t *testing.T) {
	output := `handler.go:23:2: Error return value of ` + "`" + `w.Write` + "`" + ` is not checked (errcheck)
handler.go:45:9: unused variable 'buf' (unused)
model.go:12:1: exported function Foo should have comment or be unexported (golint)
`
	results := parseGoLint(output)
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	if results[0].File != "handler.go" || results[0].Line != 23 || results[0].Rule != "errcheck" {
		t.Errorf("result 0 mismatch: %+v", results[0])
	}
	if results[1].File != "handler.go" || results[1].Line != 45 || results[1].Rule != "unused" {
		t.Errorf("result 1 mismatch: %+v", results[1])
	}
	if results[2].File != "model.go" || results[2].Line != 12 || results[2].Rule != "golint" {
		t.Errorf("result 2 mismatch: %+v", results[2])
	}
}

func TestParseGoLint_EmptyOutput(t *testing.T) {
	results := parseGoLint("")
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestParseGoLint_NoLintIssues(t *testing.T) {
	output := "INFO [runner] linters took 1.2s\n"
	results := parseGoLint(output)
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestParseRuffOutput_SingleResult(t *testing.T) {
	output := `main.py:10:5: E302 expected 2 blank lines, got 1
`
	results := parseRuffOutput(output)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	r := results[0]
	if r.File != "main.py" {
		t.Errorf("expected File=main.py, got %s", r.File)
	}
	if r.Line != 10 {
		t.Errorf("expected Line=10, got %d", r.Line)
	}
	if r.Column != 5 {
		t.Errorf("expected Column=5, got %d", r.Column)
	}
	if r.Rule != "E302" {
		t.Errorf("expected Rule=E302, got %s", r.Rule)
	}
	if r.Message != "expected 2 blank lines, got 1" {
		t.Errorf("unexpected message: %q", r.Message)
	}
	if r.Severity != "warning" {
		t.Errorf("expected Severity=warning, got %s", r.Severity)
	}
}

func TestParseRuffOutput_MultipleResults(t *testing.T) {
	output := `app/models.py:1:1: F401 ` + "`" + `os` + "`" + ` imported but unused
app/models.py:5:1: E302 expected 2 blank lines, got 1
app/views.py:12:10: E501 line too long (120 > 88 characters)
`
	results := parseRuffOutput(output)
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	if results[0].Rule != "F401" {
		t.Errorf("result 0: expected Rule=F401, got %s", results[0].Rule)
	}
	if results[1].Rule != "E302" {
		t.Errorf("result 1: expected Rule=E302, got %s", results[1].Rule)
	}
	if results[2].File != "app/views.py" || results[2].Rule != "E501" {
		t.Errorf("result 2 mismatch: %+v", results[2])
	}
}

func TestParseRuffOutput_EmptyOutput(t *testing.T) {
	results := parseRuffOutput("")
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestParseRuffOutput_AllClean(t *testing.T) {
	output := "All checks passed!\n"
	results := parseRuffOutput(output)
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}
