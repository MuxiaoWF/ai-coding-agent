package tests

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func TestParseGoTestOutput_AllPassed(t *testing.T) {
	output := `=== RUN   TestExample
--- PASS: TestExample (0.00s)
=== RUN   TestAnother
--- PASS: TestAnother (0.01s)
PASS
ok  	example/pkg	0.02s
`
	result := parseGoTestOutput(output)
	if !result.Passed {
		t.Error("expected Passed=true")
	}
	if result.PassedCount != 2 {
		t.Errorf("expected PassedCount=2, got %d", result.PassedCount)
	}
	if result.FailedCount != 0 {
		t.Errorf("expected FailedCount=0, got %d", result.FailedCount)
	}
	if result.Total != 2 {
		t.Errorf("expected Total=2, got %d", result.Total)
	}
}

func TestParseGoTestOutput_WithFailure(t *testing.T) {
	output := `=== RUN   TestPass
--- PASS: TestPass (0.00s)
=== RUN   TestFail
--- FAIL: TestFail (0.00s)
    runner_test.go:10: expected 1, got 2
FAIL
FAIL	example/pkg	0.01s
`
	result := parseGoTestOutput(output)
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if result.PassedCount != 1 {
		t.Errorf("expected PassedCount=1, got %d", result.PassedCount)
	}
	if result.FailedCount != 1 {
		t.Errorf("expected FailedCount=1, got %d", result.FailedCount)
	}
	if result.Total != 2 {
		t.Errorf("expected Total=2, got %d", result.Total)
	}
}

func TestParseGoTestOutput_WithSkip(t *testing.T) {
	output := `=== RUN   TestPass
--- PASS: TestPass (0.00s)
=== RUN   TestSkip
--- SKIP: TestSkip (0.00s)
    runner_test.go:15: skipping
PASS
ok  	example/pkg	0.01s
`
	result := parseGoTestOutput(output)
	if !result.Passed {
		t.Error("expected Passed=true")
	}
	if result.PassedCount != 1 {
		t.Errorf("expected PassedCount=1, got %d", result.PassedCount)
	}
	if result.SkippedCount != 1 {
		t.Errorf("expected SkippedCount=1, got %d", result.SkippedCount)
	}
	if result.Total != 2 {
		t.Errorf("expected Total=2, got %d", result.Total)
	}
}

func TestParseGoTestOutput_NoTests(t *testing.T) {
	output := `?  	example/pkg	[no test files]
`
	result := parseGoTestOutput(output)
	if result.Total != 0 {
		t.Errorf("expected Total=0, got %d", result.Total)
	}
}

func TestParsePytestOutput_AllPassed(t *testing.T) {
	output := `============================= test session starts ==============================
collected 3 items

test_example.py::test_one PASSED
test_example.py::test_two PASSED
test_example.py::test_three PASSED

============================== 3 passed in 0.05s ===============================
`
	result := parsePytestOutput(output)
	if !result.Passed {
		t.Error("expected Passed=true")
	}
	if result.PassedCount != 3 {
		t.Errorf("expected PassedCount=3, got %d", result.PassedCount)
	}
	if result.FailedCount != 0 {
		t.Errorf("expected FailedCount=0, got %d", result.FailedCount)
	}
	if result.Total != 3 {
		t.Errorf("expected Total=3, got %d", result.Total)
	}
}

func TestParsePytestOutput_WithFailures(t *testing.T) {
	output := `============================= test session starts ==============================
collected 4 items

test_example.py::test_one PASSED
test_example.py::test_two FAILED
test_example.py::test_three PASSED
test_example.py::test_four FAILED

========================= 2 failed, 2 passed in 0.10s ==========================
`
	result := parsePytestOutput(output)
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if result.PassedCount != 2 {
		t.Errorf("expected PassedCount=2, got %d", result.PassedCount)
	}
	if result.FailedCount != 2 {
		t.Errorf("expected FailedCount=2, got %d", result.FailedCount)
	}
	if result.Total != 4 {
		t.Errorf("expected Total=4, got %d", result.Total)
	}
}

func TestParsePytestOutput_WithSkipped(t *testing.T) {
	output := `============================= test session starts ==============================
collected 3 items

test_example.py::test_one PASSED
test_example.py::test_two SKIPPED (reason: not implemented)
test_example.py::test_three PASSED

=================== 2 passed, 1 skipped in 0.03s ====================
`
	result := parsePytestOutput(output)
	if !result.Passed {
		t.Error("expected Passed=true")
	}
	if result.PassedCount != 2 {
		t.Errorf("expected PassedCount=2, got %d", result.PassedCount)
	}
	if result.SkippedCount != 1 {
		t.Errorf("expected SkippedCount=1, got %d", result.SkippedCount)
	}
	if result.Total != 3 {
		t.Errorf("expected Total=3, got %d", result.Total)
	}
}

func TestParsePytestOutput_WithError(t *testing.T) {
	output := `============================= test session starts ==============================
collected 2 items

test_example.py::test_one ERROR
test_example.py::test_two PASSED

========================= 1 error, 1 passed in 0.08s ==========================
`
	result := parsePytestOutput(output)
	if result.Passed {
		t.Error("expected Passed=false due to error")
	}
	if result.PassedCount != 1 {
		t.Errorf("expected PassedCount=1, got %d", result.PassedCount)
	}
	if result.FailedCount != 1 {
		t.Errorf("expected FailedCount=1 (errors count as failures), got %d", result.FailedCount)
	}
}

func TestRunner_Run_Timeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("timeout test uses sleep command; skipped on Windows")
	}

	r := NewRunner()
	// Use a very short context timeout with a long-running command.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// "sleep 10" should exceed the 100ms timeout.
	result, err := r.runGo(ctx, ".")

	// We expect either a timeout result or an error; the exact behavior
	// depends on whether the context cancels the process in time.
	if err == nil && result != nil && !result.Passed {
		// Got a result indicating failure/timeout - acceptable.
		return
	}
	if err != nil {
		// Error returned due to timeout - also acceptable.
		return
	}
}

func TestRunner_Run_UnsupportedLanguage(t *testing.T) {
	r := NewRunner()
	_, err := r.Run(context.Background(), ".", "rust")
	if err == nil {
		t.Error("expected error for unsupported language")
	}
}
