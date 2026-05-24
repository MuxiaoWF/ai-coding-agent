package tests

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

// TestResult holds the parsed outcome of a test run.
type TestResult struct {
	Passed       bool
	Total        int32
	PassedCount  int32
	FailedCount  int32
	SkippedCount int32
	DurationMs   int64
	Output       string
}

// Runner executes test suites for supported languages.
type Runner struct{}

// NewRunner creates a new Runner.
func NewRunner() *Runner {
	return &Runner{}
}

// Run executes tests for the given project path and language.
// Supported languages: "go", "python".
func (r *Runner) Run(ctx context.Context, projectPath, language string) (*TestResult, error) {
	switch language {
	case "go":
		return r.runGo(ctx, projectPath)
	case "python":
		return r.runPytest(ctx, projectPath)
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
}

func (r *Runner) runGo(ctx context.Context, projectPath string) (*TestResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "test", "./...", "-v", "-count=1")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start).Milliseconds()

	output := stdout.String() + stderr.String()

	if ctx.Err() == context.DeadlineExceeded {
		return &TestResult{
			Passed:     false,
			DurationMs: duration,
			Output:     output + "\nexceeded 60s timeout",
		}, nil
	}

	result := parseGoTestOutput(output)
	result.DurationMs = duration

	// If the command failed (non-zero exit) and we haven't already recorded failures,
	// mark the overall result as failed.
	if err != nil && result.FailedCount == 0 {
		result.Passed = false
		if result.Total == 0 {
			result.FailedCount = 1
			result.Total = 1
		}
	}

	return result, nil
}

func (r *Runner) runPytest(ctx context.Context, projectPath string) (*TestResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "pytest", "-v")
	cmd.Dir = projectPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start).Milliseconds()

	output := stdout.String() + stderr.String()

	if ctx.Err() == context.DeadlineExceeded {
		return &TestResult{
			Passed:     false,
			DurationMs: duration,
			Output:     output + "\nexceeded 60s timeout",
		}, nil
	}

	result := parsePytestOutput(output)
	result.DurationMs = duration

	if err != nil && result.FailedCount == 0 {
		result.Passed = false
		if result.Total == 0 {
			result.FailedCount = 1
			result.Total = 1
		}
	}

	return result, nil
}

// --- Output parsers ---

// parseGoTestOutput parses `go test -v` output to extract test counts.
func parseGoTestOutput(output string) *TestResult {
	result := &TestResult{Passed: true}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "--- PASS:") {
			result.PassedCount++
			result.Total++
		} else if strings.HasPrefix(trimmed, "--- FAIL:") {
			result.FailedCount++
			result.Total++
			result.Passed = false
		} else if strings.HasPrefix(trimmed, "--- SKIP:") {
			result.SkippedCount++
			result.Total++
		}
	}

	// Check final status line: "ok \tpackage\t..." or "FAIL\tpackage\t..."
	// Also handle bare "PASS" or "FAIL" lines.
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "FAIL") && !strings.HasPrefix(trimmed, "--- FAIL") {
			result.Passed = false
		}
	}

	if result.FailedCount > 0 {
		result.Passed = false
	}

	return result
}

var pytestSummaryRe = regexp.MustCompile(`(\d+) passed`)

func parsePytestOutput(output string) *TestResult {
	result := &TestResult{Passed: true}

	// Look for the summary line like:
	// "=== 5 passed, 2 failed, 1 skipped in 1.23s ==="
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.Contains(trimmed, "passed") && !strings.Contains(trimmed, "failed") && !strings.Contains(trimmed, "error") {
			continue
		}
		// Only process lines that look like a summary (contain "in" with seconds).
		if !strings.Contains(trimmed, " in ") {
			continue
		}

		if n := extractIntBefore(trimmed, "passed"); n > 0 {
			result.PassedCount = int32(n)
		}
		if n := extractIntBefore(trimmed, "failed"); n > 0 {
			result.FailedCount = int32(n)
			result.Passed = false
		}
		if n := extractIntBefore(trimmed, "skipped"); n > 0 {
			result.SkippedCount = int32(n)
		}
		if n := extractIntBefore(trimmed, "error"); n > 0 {
			result.FailedCount += int32(n)
			result.Passed = false
		}
	}

	result.Total = result.PassedCount + result.FailedCount + result.SkippedCount

	if result.FailedCount > 0 {
		result.Passed = false
	}

	return result
}

// extractIntBefore finds the integer immediately preceding the given keyword in text.
func extractIntBefore(text, keyword string) int {
	idx := strings.Index(text, keyword)
	if idx <= 0 {
		return 0
	}
	prefix := strings.TrimSpace(text[:idx])
	// Walk backwards to find the number.
	parts := strings.Fields(prefix)
	if len(parts) == 0 {
		return 0
	}
	n, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return 0
	}
	return n
}
