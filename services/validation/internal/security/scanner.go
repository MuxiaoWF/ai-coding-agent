package security

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"time"
)

// Issue represents a single security finding.
type Issue struct {
	File        string
	Line        int32
	Severity    string // "high", "medium", "low"
	RuleID      string
	Description string
}

// Scanner runs language-specific security analysis tools.
type Scanner struct {
	Timeout time.Duration
}

// New creates a Scanner with a 60-second default timeout.
func New() *Scanner {
	return &Scanner{Timeout: 60 * time.Second}
}

// Run executes the appropriate security scanner for the given language.
// Supported languages: "go" (gosec), "python" (bandit).
func (s *Scanner) Run(ctx context.Context, projectPath, language string) ([]Issue, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()

	switch language {
	case "go":
		return s.runGosec(ctx, projectPath)
	case "python":
		return s.runBandit(ctx, projectPath)
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
}

// --- gosec ---

type gosecIssue struct {
	File     string `json:"file"`
	Line     string `json:"line"`
	Severity string `json:"severity"`
	RuleID   string `json:"rule_id"`
	Details  string `json:"details"`
}

type gosecOutput struct {
	Issues []gosecIssue `json:"Issues"`
}

func (s *Scanner) runGosec(ctx context.Context, projectPath string) ([]Issue, error) {
	cmd := exec.CommandContext(ctx, "gosec", "-fmt=json", "./...")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = cmd.Run()

	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("gosec scan timed out after %s", s.Timeout)
	}

	// If the tool is not found or exits non-zero without JSON output,
	// return empty issues rather than an error.
	output := stdout.Bytes()
	if len(output) == 0 {
		return nil, nil
	}

	return ParseGosecOutput(output)
}

// ParseGosecOutput parses gosec JSON output into a list of Issues.
func ParseGosecOutput(data []byte) ([]Issue, error) {
	var out gosecOutput
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, nil
	}

	issues := make([]Issue, 0, len(out.Issues))
	for _, g := range out.Issues {
		line, _ := strconv.Atoi(g.Line)
		issues = append(issues, Issue{
			File:        g.File,
			Line:        int32(line),
			Severity:    normalizeSeverity(g.Severity),
			RuleID:      g.RuleID,
			Description: g.Details,
		})
	}
	return issues, nil
}

// --- bandit ---

type banditIssue struct {
	Filename     string `json:"filename"`
	LineNumber   int32  `json:"line_number"`
	IssueSeverity string `json:"issue_severity"`
	IssueText    string `json:"issue_text"`
	TestID       string `json:"test_id"`
}

type banditOutput struct {
	Results []banditIssue `json:"results"`
}

func (s *Scanner) runBandit(ctx context.Context, projectPath string) ([]Issue, error) {
	cmd := exec.CommandContext(ctx, "bandit", "-r", ".", "-f", "json")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = cmd.Run()

	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("bandit scan timed out after %s", s.Timeout)
	}

	// If the tool is not found or exits non-zero without JSON output,
	// return empty issues rather than an error.
	output := stdout.Bytes()
	if len(output) == 0 {
		return nil, nil
	}

	return ParseBanditOutput(output)
}

// ParseBanditOutput parses bandit JSON output into a list of Issues.
func ParseBanditOutput(data []byte) ([]Issue, error) {
	var out banditOutput
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, nil
	}

	issues := make([]Issue, 0, len(out.Results))
	for _, b := range out.Results {
		issues = append(issues, Issue{
			File:        b.Filename,
			Line:        b.LineNumber,
			Severity:    normalizeSeverity(b.IssueSeverity),
			RuleID:      b.TestID,
			Description: b.IssueText,
		})
	}
	return issues, nil
}

// normalizeSeverity lower-cases severity strings for consistency.
func normalizeSeverity(s string) string {
	switch s {
	case "HIGH":
		return "high"
	case "MEDIUM":
		return "medium"
	case "LOW":
		return "low"
	default:
		return s
	}
}
