package llm

import (
	"testing"

	"github.com/cloudwego/eino/schema"

	"ai-coding-agent/services/agent/internal/react"
)

func TestToEinoMessages(t *testing.T) {
	messages := []react.Message{
		{Role: "system", Content: "You are helpful"},
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there"},
	}

	einoMsgs := toEinoMessages(messages)

	if len(einoMsgs) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(einoMsgs))
	}

	tests := []struct {
		index           int
		expectedRole    schema.RoleType
		expectedContent string
	}{
		{0, schema.System, "You are helpful"},
		{1, schema.User, "Hello"},
		{2, schema.Assistant, "Hi there"},
	}

	for _, tt := range tests {
		msg := einoMsgs[tt.index]
		if msg.Role != tt.expectedRole {
			t.Errorf("message[%d].Role = %q, want %q", tt.index, msg.Role, tt.expectedRole)
		}
		if msg.Content != tt.expectedContent {
			t.Errorf("message[%d].Content = %q, want %q", tt.index, msg.Content, tt.expectedContent)
		}
	}
}

func TestToEinoMessages_Empty(t *testing.T) {
	einoMsgs := toEinoMessages(nil)
	if len(einoMsgs) != 0 {
		t.Fatalf("expected 0 messages, got %d", len(einoMsgs))
	}
}

func TestToEinoMessages_UnknownRole(t *testing.T) {
	messages := []react.Message{
		{Role: "user", Content: "hi"},
		{Role: "tool", Content: "ignored"},
		{Role: "assistant", Content: "reply"},
	}

	einoMsgs := toEinoMessages(messages)

	// "tool" role is unknown and should be skipped
	if len(einoMsgs) != 2 {
		t.Fatalf("expected 2 messages (unknown role skipped), got %d", len(einoMsgs))
	}
}

func TestNew_RequiresAPIKey(t *testing.T) {
	_, err := New(t.Context(), "openai", "", "gpt-4o")
	if err == nil {
		t.Fatal("expected error when API key is empty")
	}
}

func TestNew_UnsupportedProvider(t *testing.T) {
	_, err := New(t.Context(), "unsupported", "key", "model")
	if err == nil {
		t.Fatal("expected error for unsupported provider")
	}
}
