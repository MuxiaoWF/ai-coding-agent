package types

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Error represents a single type-check error.
type Error struct {
	File    string
	Line    int32
	Message string
}

// Result holds the outcome of a type-check run.
type Result struct {
	Passed bool
	Errors []Error
}

// Checker runs type-checking tools for supported languages.
type Checker struct {
	Timeout time.Duration
}

// New creates a Checker with a 60-second default timeout.
func New() *Checker {
	return &Checker{Timeout: 60 * time.Second}
}

// Run executes the type checker for the given project path and language.
// Supported languages: "go" (go vet), "python" (mypy).
func (c *Checker) Run(ctx context.Context, projectPath, language string) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	switch language {
	case "go":
		return c.runGoVet(ctx, projectPath)
	case "python":
		return c.runMypy(ctx, projectPath)
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
}

func (c *Checker) runGoVet(ctx context.Context, projectPath string) (*Result, error) {
	cmd := exec.CommandContext(ctx, "go", "vet", "./...")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()

	if ctx.Err() == context.DeadlineExceeded {
		return &Result{
			Passed: false,
		}, fmt.Errorf("go vet exceeded %s timeout", c.Timeout)
	}

	// go vet exits 0 when clean, non-zero on errors.
	if err == nil {
		return &Result{Passed: true}, nil
	}

	return ParseGoVetOutput(output), nil
}

func (c *Checker) runMypy(ctx context.Context, projectPath string) (*Result, error) {
	cmd := exec.CommandContext(ctx, "mypy", "--no-error-summary", ".")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()

	if ctx.Err() == context.DeadlineExceeded {
		return &Result{
			Passed: false,
		}, fmt.Errorf("mypy exceeded %s timeout", c.Timeout)
	}

	// mypy returns non-zero when it finds errors; we still need to parse the
	// output to distinguish actual "error:" lines from other severities.
	if err != nil && strings.TrimSpace(output) == "" {
		return &Result{Passed: false}, fmt.Errorf("mypy failed: %w", err)
	}

	return ParseMypyOutput(output), nil
}

// goVetLineRe matches lines like "file.go:10:5: some error message"
var goVetLineRe = regexp.MustCompile(`^(.+?):(\d+)(?::(\d+))?:\s+(.+)$`)

// ParseGoVetOutput parses go vet output into a Result.
func ParseGoVetOutput(output string) *Result {
	result := &Result{Passed: true}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := goVetLineRe.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		lineNum, err := strconv.Atoi(matches[2])
		if err != nil {
			continue
		}

		result.Errors = append(result.Errors, Error{
			File:    matches[1],
			Line:    int32(lineNum),
			Message: matches[4],
		})
	}

	if len(result.Errors) > 0 {
		result.Passed = false
	}

	return result
}

// mypyLineRe matches lines like "file.py:10: error: Incompatible types"
// Also handles column variant: "file.py:10:15: error: ..."
var mypyLineRe = regexp.MustCompile(`^(.+?):(\d+)(?::\d+)?:\s+(error|warning|note):\s+(.+)$`)

// ParseMypyOutput parses mypy output into a Result.
// Only lines with "error:" severity are counted; "note:" and "warning:" are skipped.
func ParseMypyOutput(output string) *Result {
	result := &Result{Passed: true}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := mypyLineRe.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		severity := matches[3]
		if severity != "error" {
			continue
		}

		lineNum, err := strconv.Atoi(matches[2])
		if err != nil {
			continue
		}

		result.Errors = append(result.Errors, Error{
			File:    matches[1],
			Line:    int32(lineNum),
			Message: matches[4],
		})
	}

	if len(result.Errors) > 0 {
		result.Passed = false
	}

	return result
}
