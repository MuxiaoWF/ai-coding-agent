package review

import (
	"testing"
)

func TestParseReviewResponse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{
			name: "valid JSON array",
			input: `[
				{"file": "main.go", "line": 10, "severity": "warning", "comment": "unused variable"},
				{"file": "util.go", "line": 25, "severity": "error", "comment": "nil pointer dereference"}
			]`,
			want: 2,
		},
		{
			name:  "JSON wrapped in markdown fences",
			input: "```json\n[{\"file\": \"a.go\", \"line\": 1, \"severity\": \"suggestion\", \"comment\": \"rename\"}]\n```",
			want:  1,
		},
		{
			name:  "JSON with explanation text",
			input: "Here are the issues I found:\n[{\"file\": \"b.go\", \"line\": 5, \"severity\": \"error\", \"comment\": \"bug\"}]\nOverall looks good.",
			want:  1,
		},
		{
			name:  "empty array",
			input: "[]",
			want:  0,
		},
		{
			name:  "no JSON in response",
			input: "No issues found. The code looks great!",
			want:  0,
		},
		{
			name:    "malformed JSON",
			input:   "[{broken json",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseReviewResponse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseReviewResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(got) != tt.want {
				t.Errorf("parseReviewResponse() returned %d comments, want %d", len(got), tt.want)
			}
		})
	}
}

func TestParseReviewResponseFields(t *testing.T) {
	input := `[{"file": "main.go", "line": 42, "severity": "error", "comment": "division by zero"}]`
	comments, err := parseReviewResponse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(comments))
	}

	c := comments[0]
	if c.File != "main.go" {
		t.Errorf("File = %q, want %q", c.File, "main.go")
	}
	if c.Line != 42 {
		t.Errorf("Line = %d, want %d", c.Line, 42)
	}
	if c.Severity != "error" {
		t.Errorf("Severity = %q, want %q", c.Severity, "error")
	}
	if c.Comment != "division by zero" {
		t.Errorf("Comment = %q, want %q", c.Comment, "division by zero")
	}
}
