package lint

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

// Result represents a single lint finding.
type Result struct {
	File     string
	Line     int32
	Column   int32
	Severity string // "error", "warning", "info"
	Message  string
	Rule     string
}

// Runner executes linters for supported languages.
type Runner struct {
	Timeout time.Duration
}

// New creates a Runner with a default 60-second timeout.
func New() *Runner {
	return &Runner{Timeout: 60 * time.Second}
}

// Run executes the appropriate linter for the given language and returns
// structured lint results. Supported languages: "go", "python".
func (r *Runner) Run(ctx context.Context, projectPath, language string) ([]Result, error) {
	ctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()

	switch language {
	case "go":
		return r.runGolangciLint(ctx, projectPath)
	case "python":
		return r.runRuff(ctx, projectPath)
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
}

func (r *Runner) runGolangciLint(ctx context.Context, projectPath string) ([]Result, error) {
	cmd := exec.CommandContext(ctx, "golangci-lint", "run", "--out-format=line-number", "./...")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = cmd.Run() // golangci-lint returns non-zero on lint errors; that is expected

	if ctx.Err() == context.DeadlineExceeded {
		return nil, ctx.Err()
	}

	return parseGoLint(stdout.String() + stderr.String()), nil
}

func (r *Runner) runRuff(ctx context.Context, projectPath string) ([]Result, error) {
	cmd := exec.CommandContext(ctx, "ruff", "check", "--output-format=text", ".")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = cmd.Run() // ruff returns non-zero when it finds issues; that is expected

	if ctx.Err() == context.DeadlineExceeded {
		return nil, ctx.Err()
	}

	return parseRuffOutput(stdout.String() + stderr.String()), nil
}

// goLintRe matches golangci-lint line-number output:
// file.go:10:5: some error message (rule-name)
var goLintRe = regexp.MustCompile(`^(.+?):(\d+):(\d+):\s+(.+?)\s+\(([^)]+)\)\s*$`)

// parseGoLint parses golangci-lint --out-format=line-number output.
func parseGoLint(output string) []Result {
	var results []Result
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := goLintRe.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		lineNum, _ := strconv.Atoi(matches[2])
		colNum, _ := strconv.Atoi(matches[3])

		results = append(results, Result{
			File:     matches[1],
			Line:     int32(lineNum),
			Column:   int32(colNum),
			Severity: "error",
			Message:  strings.TrimSpace(matches[4]),
			Rule:     matches[5],
		})
	}

	return results
}

// ruffRe matches ruff output:
// file.py:10:5: E302 expected 2 blank lines, got 1
var ruffRe = regexp.MustCompile(`^(.+?):(\d+):(\d+):\s+([A-Z]\d+)\s+(.+)$`)

// parseRuffOutput parses ruff check --output-format=text output.
func parseRuffOutput(output string) []Result {
	var results []Result
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := ruffRe.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		lineNum, _ := strconv.Atoi(matches[2])
		colNum, _ := strconv.Atoi(matches[3])

		results = append(results, Result{
			File:     matches[1],
			Line:     int32(lineNum),
			Column:   int32(colNum),
			Severity: "warning",
			Message:  strings.TrimSpace(matches[5]),
			Rule:     matches[4],
		})
	}

	return results
}
