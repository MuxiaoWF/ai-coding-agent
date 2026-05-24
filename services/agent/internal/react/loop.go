package react

import (
	"context"
	"encoding/json"
	"fmt"

	"ai-coding-agent/services/agent/internal/tools"
)

// Message represents a chat message in the conversation.
type Message struct {
	Role    string // "system", "user", "assistant"
	Content string
}

// Event represents an event emitted during the ReAct loop.
type Event struct {
	Type    string // "thought", "action", "tool_output", "done", "error"
	Content string
}

// LLMClient is the interface for interacting with a language model.
type LLMClient interface {
	Chat(ctx context.Context, messages []Message) (string, error)
}

// llmResponse represents the expected JSON structure from the LLM.
type llmResponse struct {
	Thought string         `json:"thought"`
	Action  string         `json:"action"`
	Summary string         `json:"summary"`
	Args    map[string]any `json:"args"`
}

// StepData contains data from a single ReAct loop iteration.
type StepData struct {
	StepNumber  int
	Thought     string
	Action      string
	ActionInput map[string]any
	Observation string
}

// ReActLoop implements the ReAct (Reasoning + Acting) pattern.
type ReActLoop struct {
	llm           LLMClient
	tools         *tools.Registry
	maxIterations int
	onStep        func(ctx context.Context, sessionID string, step StepData) // optional callback
}

// NewReActLoop creates a new ReAct loop.
func NewReActLoop(llm LLMClient, toolRegistry *tools.Registry, maxIterations int) *ReActLoop {
	return &ReActLoop{
		llm:           llm,
		tools:         toolRegistry,
		maxIterations: maxIterations,
	}
}

// OnStep sets an optional callback that is invoked after each successful tool execution.
func (r *ReActLoop) OnStep(fn func(ctx context.Context, sessionID string, step StepData)) {
	r.onStep = fn
}

// Run executes the ReAct loop. Returns all events produced during execution.
func (r *ReActLoop) Run(ctx context.Context, sessionID, userMsg string) ([]Event, error) {
	var events []Event

	systemPrompt := r.buildSystemPrompt()
	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userMsg},
	}

	for i := 0; i < r.maxIterations; i++ {
		// Call LLM
		response, err := r.llm.Chat(ctx, messages)
		if err != nil {
			events = append(events, Event{Type: "error", Content: fmt.Sprintf("LLM error: %v", err)})
			events = append(events, Event{Type: "done", Content: "Error occurred during processing."})
			return events, nil
		}

		// Parse JSON response
		resp := r.parseResponse(response)

		// Emit thought event if present
		if resp.Thought != "" {
			events = append(events, Event{Type: "thought", Content: resp.Thought})
		}

		// Handle finish action
		if resp.Action == "finish" {
			summary := resp.Summary
			if summary == "" {
				summary = resp.Thought
			}
			events = append(events, Event{Type: "done", Content: summary})
			return events, nil
		}

		// Handle tool action
		toolName := resp.Action
		actionJSON, _ := json.Marshal(map[string]any{
			"tool_name": toolName,
			"args":      resp.Args,
		})
		events = append(events, Event{Type: "action", Content: string(actionJSON)})

		// Look up tool
		tool, ok := r.tools.Get(toolName)
		if !ok {
			errMsg := fmt.Sprintf("Tool '%s' not found.", toolName)
			events = append(events, Event{Type: "tool_output", Content: errMsg})

			// Add observation to messages for next iteration
			messages = append(messages, Message{Role: "assistant", Content: response})
			messages = append(messages, Message{Role: "user", Content: fmt.Sprintf("Observation: %s", errMsg)})
			continue
		}

		// Execute tool
		result, err := tool.Execute(ctx, resp.Args)
		if err != nil {
			errMsg := fmt.Sprintf("Tool '%s' execution error: %v", toolName, err)
			events = append(events, Event{Type: "tool_output", Content: errMsg})

			messages = append(messages, Message{Role: "assistant", Content: response})
			messages = append(messages, Message{Role: "user", Content: fmt.Sprintf("Observation: %s", errMsg)})
			continue
		}

		// Emit tool output
		outputContent := result.Output
		if !result.Success {
			outputContent = fmt.Sprintf("Tool failed: %s", result.Output)
		}
		events = append(events, Event{Type: "tool_output", Content: outputContent})

		// Call onStep callback if set
		if r.onStep != nil {
			r.onStep(ctx, sessionID, StepData{
				StepNumber:  i,
				Thought:     resp.Thought,
				Action:      resp.Action,
				ActionInput: resp.Args,
				Observation: outputContent,
			})
		}

		// Add assistant response and observation to messages
		messages = append(messages, Message{Role: "assistant", Content: response})
		messages = append(messages, Message{Role: "user", Content: fmt.Sprintf("Observation: %s", outputContent)})
	}

	// Max iterations reached
	events = append(events, Event{
		Type:    "done",
		Content: "Reached maximum iterations. Processing stopped.",
	})
	return events, nil
}

// buildSystemPrompt creates the system prompt with tool descriptions.
func (r *ReActLoop) buildSystemPrompt() string {
	toolDesc := r.tools.ToolDescriptions()
	return fmt.Sprintf(`You are a helpful coding assistant. You have access to the following tools:

%s
To use a tool, respond with a JSON object in this exact format:
{"thought": "your reasoning about what to do next", "action": "tool_name", "args": {"arg1": "value1"}}

When you have completed the task, respond with:
{"thought": "your final reasoning", "action": "finish", "summary": "brief summary of what was accomplished"}

Always respond with valid JSON only. No additional text.`, toolDesc)
}

// parseResponse attempts to parse the LLM response as JSON.
// If parsing fails, it returns a thought+finish response.
func (r *ReActLoop) parseResponse(response string) llmResponse {
	var resp llmResponse
	if err := json.Unmarshal([]byte(response), &resp); err != nil {
		// If JSON parsing fails, treat the entire response as a thought and finish.
		return llmResponse{
			Thought: response,
			Action:  "finish",
			Summary: response,
		}
	}
	return resp
}
