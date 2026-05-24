package security

import (
	"context"
	"testing"
)

func TestParseGosecOutput_WithIssues(t *testing.T) {
	data := []byte(`{
		"Issues": [
			{
				"file": "/app/main.go",
				"line": "10",
				"severity": "HIGH",
				"rule_id": "G101",
				"details": "hardcoded credentials detected"
			},
			{
				"file": "/app/handler.go",
				"line": "42",
				"severity": "MEDIUM",
				"rule_id": "G304",
				"details": "file path provided as taint input"
			}
		]
	}`)

	issues, err := ParseGosecOutput(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(issues))
	}

	if issues[0].File != "/app/main.go" {
		t.Errorf("expected file /app/main.go, got %s", issues[0].File)
	}
	if issues[0].Line != 10 {
		t.Errorf("expected line 10, got %d", issues[0].Line)
	}
	if issues[0].Severity != "high" {
		t.Errorf("expected severity high, got %s", issues[0].Severity)
	}
	if issues[0].RuleID != "G101" {
		t.Errorf("expected rule_id G101, got %s", issues[0].RuleID)
	}
	if issues[0].Description != "hardcoded credentials detected" {
		t.Errorf("unexpected description: %s", issues[0].Description)
	}

	if issues[1].File != "/app/handler.go" {
		t.Errorf("expected file /app/handler.go, got %s", issues[1].File)
	}
	if issues[1].Line != 42 {
		t.Errorf("expected line 42, got %d", issues[1].Line)
	}
	if issues[1].Severity != "medium" {
		t.Errorf("expected severity medium, got %s", issues[1].Severity)
	}
}

func TestParseGosecOutput_Empty(t *testing.T) {
	data := []byte(`{"Issues": []}`)

	issues, err := ParseGosecOutput(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Errorf("expected 0 issues, got %d", len(issues))
	}
}

func TestParseGosecOutput_InvalidJSON(t *testing.T) {
	data := []byte(`not valid json`)

	issues, err := ParseGosecOutput(data)
	if err != nil {
		t.Fatalf("expected nil error for invalid JSON, got: %v", err)
	}
	if issues != nil {
		t.Errorf("expected nil issues for invalid JSON, got %v", issues)
	}
}

func TestParseBanditOutput_WithIssues(t *testing.T) {
	data := []byte(`{
		"results": [
			{
				"filename": "app/views.py",
				"line_number": 15,
				"issue_severity": "HIGH",
				"issue_text": "Use of unsafe yaml load",
				"test_id": "B506"
			},
			{
				"filename": "app/utils.py",
				"line_number": 8,
				"issue_severity": "LOW",
				"issue_text": "try_except_pass detected",
				"test_id": "B110"
			}
		]
	}`)

	issues, err := ParseBanditOutput(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(issues))
	}

	if issues[0].File != "app/views.py" {
		t.Errorf("expected file app/views.py, got %s", issues[0].File)
	}
	if issues[0].Line != 15 {
		t.Errorf("expected line 15, got %d", issues[0].Line)
	}
	if issues[0].Severity != "high" {
		t.Errorf("expected severity high, got %s", issues[0].Severity)
	}
	if issues[0].RuleID != "B506" {
		t.Errorf("expected rule_id B506, got %s", issues[0].RuleID)
	}
	if issues[0].Description != "Use of unsafe yaml load" {
		t.Errorf("unexpected description: %s", issues[0].Description)
	}

	if issues[1].File != "app/utils.py" {
		t.Errorf("expected file app/utils.py, got %s", issues[1].File)
	}
	if issues[1].Severity != "low" {
		t.Errorf("expected severity low, got %s", issues[1].Severity)
	}
}

func TestParseBanditOutput_Empty(t *testing.T) {
	data := []byte(`{"results": []}`)

	issues, err := ParseBanditOutput(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Errorf("expected 0 issues, got %d", len(issues))
	}
}

func TestParseBanditOutput_InvalidJSON(t *testing.T) {
	data := []byte(`not valid json`)

	issues, err := ParseBanditOutput(data)
	if err != nil {
		t.Fatalf("expected nil error for invalid JSON, got: %v", err)
	}
	if issues != nil {
		t.Errorf("expected nil issues for invalid JSON, got %v", issues)
	}
}

func TestScanner_Run_UnsupportedLanguage(t *testing.T) {
	s := New()
	_, err := s.Run(context.Background(), ".", "rust")
	if err == nil {
		t.Error("expected error for unsupported language")
	}
}

func TestNormalizeSeverity(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"HIGH", "high"},
		{"MEDIUM", "medium"},
		{"LOW", "low"},
		{"high", "high"},
		{"UNKNOWN", "UNKNOWN"},
	}
	for _, tt := range tests {
		got := normalizeSeverity(tt.input)
		if got != tt.want {
			t.Errorf("normalizeSeverity(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
