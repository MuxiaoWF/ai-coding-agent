package react

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"ai-coding-agent/services/agent/internal/tools"
)

// mockLLM implements LLMClient for testing.
type mockLLM struct {
	responses []string
	callCount int
}

func (m *mockLLM) Chat(ctx context.Context, messages []Message) (string, error) {
	if m.callCount >= len(m.responses) {
		// Default: return a finish action if we run out of responses.
		return `{"thought":"no more responses","action":"finish","summary":"default finish"}`, nil
	}
	resp := m.responses[m.callCount]
	m.callCount++
	return resp, nil
}

func TestReActLoop_SimpleFinish(t *testing.T) {
	mock := &mockLLM{
		responses: []string{
			`{"thought": "I understand", "action": "finish", "summary": "Done"}`,
		},
	}
	registry := tools.NewRegistry()
	loop := NewReActLoop(mock, registry, 5)

	events, err := loop.Run(context.Background(), "test-session", "Hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(events) == 0 {
		t.Fatal("expected events list to be non-empty")
	}

	lastEvent := events[len(events)-1]
	if lastEvent.Type != "done" {
		t.Errorf("expected last event type 'done', got '%s'", lastEvent.Type)
	}
	if !strings.Contains(lastEvent.Content, "Done") {
		t.Errorf("expected last event content to contain 'Done', got '%s'", lastEvent.Content)
	}
}

func TestReActLoop_UsesToolThenFinish(t *testing.T) {
	// First call: use read_file tool. Second call: finish.
	mock := &mockLLM{
		responses: []string{
			`{"thought": "I need to read the file", "action": "read_file", "args": {"path": "/test.txt"}}`,
			`{"thought": "Got the file contents", "action": "finish", "summary": "File read successfully"}`,
		},
	}

	registry := tools.NewRegistry()
	registry.Register(&tools.Tool{
		Name:        "read_file",
		Description: "Reads a file",
		Execute: func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
			return &tools.ToolResult{
				Output:  "file contents here",
				Success: true,
			}, nil
		},
	})

	loop := NewReActLoop(mock, registry, 5)
	events, err := loop.Run(context.Background(), "test-session", "Read /test.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Collect event types
	var eventTypes []string
	for _, e := range events {
		eventTypes = append(eventTypes, e.Type)
	}

	// Should have thought, action, tool_output, thought, done
	hasAction := false
	hasToolOutput := false
	lastIsDone := false

	for _, e := range events {
		if e.Type == "action" {
			hasAction = true
		}
		if e.Type == "tool_output" {
			hasToolOutput = true
		}
	}

	lastEvent := events[len(events)-1]
	if lastEvent.Type == "done" {
		lastIsDone = true
	}

	if !hasAction {
		t.Errorf("expected an 'action' event, got types: %v", eventTypes)
	}
	if !hasToolOutput {
		t.Errorf("expected a 'tool_output' event, got types: %v", eventTypes)
	}
	if !lastIsDone {
		t.Errorf("expected last event to be 'done', got '%s'", lastEvent.Type)
	}

	// Verify the tool_output contains the tool result
	for _, e := range events {
		if e.Type == "tool_output" && strings.Contains(e.Content, "file contents here") {
			// Good
			return
		}
	}
	t.Error("expected tool_output event to contain 'file contents here'")

	// Verify the action event content mentions read_file
	for _, e := range events {
		if e.Type == "action" {
			var actionData map[string]any
			if err := json.Unmarshal([]byte(e.Content), &actionData); err == nil {
				if name, ok := actionData["tool_name"].(string); ok && name == "read_file" {
					return
				}
			}
			// Also accept plain text mentioning read_file
			if strings.Contains(e.Content, "read_file") {
				return
			}
		}
	}
	t.Error("expected action event to reference 'read_file' tool")
}

func TestReActLoop_MaxIterations(t *testing.T) {
	// LLM always returns actions, never finishes.
	mock := &mockLLM{
		responses: []string{
			`{"thought": "Let me think", "action": "do_something", "args": {}}`,
			`{"thought": "Let me think more", "action": "do_something_else", "args": {}}`,
			`{"thought": "Still thinking", "action": "keep_going", "args": {}}`,
		},
	}

	registry := tools.NewRegistry()
	// Register a dummy tool so actions don't fail
	registry.Register(&tools.Tool{
		Name:        "do_something",
		Description: "Does something",
		Execute: func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
			return &tools.ToolResult{Output: "ok", Success: true}, nil
		},
	})
	registry.Register(&tools.Tool{
		Name:        "do_something_else",
		Description: "Does something else",
		Execute: func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
			return &tools.ToolResult{Output: "ok", Success: true}, nil
		},
	})
	registry.Register(&tools.Tool{
		Name:        "keep_going",
		Description: "Keeps going",
		Execute: func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
			return &tools.ToolResult{Output: "ok", Success: true}, nil
		},
	})

	loop := NewReActLoop(mock, registry, 2)
	events, err := loop.Run(context.Background(), "test-session", "Do something infinite")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(events) == 0 {
		t.Fatal("expected events list to be non-empty")
	}

	lastEvent := events[len(events)-1]
	if lastEvent.Type != "done" {
		t.Errorf("expected last event type 'done', got '%s'", lastEvent.Type)
	}
	if !strings.Contains(lastEvent.Content, "maximum") {
		t.Errorf("expected 'maximum' in last event content, got '%s'", lastEvent.Content)
	}
}

func TestReActLoop_UnknownTool(t *testing.T) {
	mock := &mockLLM{
		responses: []string{
			`{"thought": "I'll try something", "action": "nonexistent_tool", "args": {}}`,
			`{"thought": "That didn't work", "action": "finish", "summary": "Tool not found"}`,
		},
	}

	registry := tools.NewRegistry()
	loop := NewReActLoop(mock, registry, 5)

	events, err := loop.Run(context.Background(), "test-session", "Do something")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have a tool_output event indicating the tool was not found
	foundError := false
	for _, e := range events {
		if e.Type == "tool_output" && strings.Contains(e.Content, "not found") {
			foundError = true
			break
		}
	}
	if !foundError {
		t.Error("expected tool_output event indicating tool not found")
	}

	// Should still finish
	lastEvent := events[len(events)-1]
	if lastEvent.Type != "done" {
		t.Errorf("expected last event type 'done', got '%s'", lastEvent.Type)
	}
}

func TestReActLoop_OnStepCallback(t *testing.T) {
	llm := &mockLLM{
		responses: []string{
			`{"thought": "need to read", "action": "read_file", "args": {"path": "test.txt"}}`,
			`{"thought": "done", "action": "finish", "summary": "Complete"}`,
		},
	}
	registry := tools.NewRegistry()
	registry.Register(&tools.Tool{
		Name:        "read_file",
		Description: "Reads a file",
		Execute: func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
			return &tools.ToolResult{Output: "file content", Success: true}, nil
		},
	})

	var capturedSteps []StepData
	loop := NewReActLoop(llm, registry, 5)
	loop.OnStep(func(ctx context.Context, sessionID string, step StepData) {
		capturedSteps = append(capturedSteps, step)
	})

	_, err := loop.Run(context.Background(), "test-session", "read test.txt")
	if err != nil {
		t.Fatal(err)
	}

	if len(capturedSteps) != 1 {
		t.Errorf("expected 1 step callback, got %d", len(capturedSteps))
	}
	if capturedSteps[0].Action != "read_file" {
		t.Errorf("expected action 'read_file', got %q", capturedSteps[0].Action)
	}
	if capturedSteps[0].Thought != "need to read" {
		t.Errorf("expected thought 'need to read', got %q", capturedSteps[0].Thought)
	}
	if capturedSteps[0].Observation != "file content" {
		t.Errorf("expected observation 'file content', got %q", capturedSteps[0].Observation)
	}
}
