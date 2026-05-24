package terminal

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunner_Run_Success(t *testing.T) {
	r := NewRunner()
	result, err := r.Run("echo hello", "", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", result.ExitCode)
	}
	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Errorf("expected stdout 'hello', got %q", result.Stdout)
	}
}

func TestRunner_Run_WithWorkingDir(t *testing.T) {
	r := NewRunner()
	tmpDir := t.TempDir()

	var cmd string
	if runtime.GOOS == "windows" {
		cmd = "cd"
	} else {
		cmd = "pwd"
	}
	result, err := r.Run(cmd, tmpDir, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := filepath.Clean(tmpDir)
	actual := filepath.Clean(strings.TrimSpace(result.Stdout))

	// Case-insensitive comparison on Windows since paths may differ in casing.
	if runtime.GOOS == "windows" {
		if !strings.EqualFold(actual, expected) {
			t.Errorf("expected working dir %q, got %q", expected, actual)
		}
	} else {
		if actual != expected {
			t.Errorf("expected working dir %q, got %q", expected, actual)
		}
	}
}

func TestRunner_Run_Timeout(t *testing.T) {
	r := NewRunner()
	var cmd string
	if runtime.GOOS == "windows" {
		// ping -n 11 waits ~10 seconds; timeout at 1s should kill it.
		cmd = "ping -n 11 127.0.0.1"
	} else {
		cmd = "sleep 10"
	}
	_, err := r.Run(cmd, "", 1)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected timeout error message, got: %v", err)
	}
}

func TestRunner_Run_ExitCode(t *testing.T) {
	r := NewRunner()
	result, err := r.Run("exit 1", "", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode == 0 {
		t.Errorf("expected non-zero exit code, got %d", result.ExitCode)
	}
}

func TestRunner_Run_InvalidCommand(t *testing.T) {
	r := NewRunner()
	result, err := r.Run("nonexistent_command_xyz", "", 0)
	if runtime.GOOS == "windows" {
		// On Windows, cmd /c returns exit code 1 for unknown commands instead of an error.
		if err != nil && result == nil {
			// Either an error or a non-zero exit code is acceptable.
			t.Fatalf("unexpected error: %v", err)
		}
		if result != nil && result.ExitCode == 0 {
			t.Fatal("expected non-zero exit code for nonexistent command")
		}
	} else {
		if err == nil {
			t.Fatal("expected error for nonexistent command, got nil")
		}
	}
}

func TestRunner_Run_InvalidWorkingDir(t *testing.T) {
	r := NewRunner()
	_, err := r.Run("echo hello", "/nonexistent/path/12345", 0)
	if err == nil {
		t.Fatal("expected error for invalid working dir, got nil")
	}
}

func TestRunner_Run_DefaultTimeout(t *testing.T) {
	r := NewRunner()
	result, err := r.Run("echo test", "", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", result.ExitCode)
	}
}

func TestRunner_Run_MaxTimeout(t *testing.T) {
	r := NewRunner()
	result, err := r.Run("echo test", "", 999)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", result.ExitCode)
	}
	if strings.TrimSpace(result.Stdout) != "test" {
		t.Errorf("expected stdout 'test', got %q", result.Stdout)
	}
}

func TestRunner_Run_CapturesStderr(t *testing.T) {
	r := NewRunner()
	var cmd string
	if runtime.GOOS == "windows" {
		cmd = "echo errout 1>&2"
	} else {
		cmd = "echo errout >&2"
	}
	result, err := r.Run(cmd, "", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result.Stderr, "errout") {
		t.Errorf("expected stderr to contain 'errout', got stdout=%q stderr=%q", result.Stdout, result.Stderr)
	}
}
