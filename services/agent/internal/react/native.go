package react

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"ai-coding-agent/services/agent/internal/tools"
)

// NativeReActLoop uses Eino's native tool calling instead of JSON prompt parsing.
type NativeReActLoop struct {
	model         model.ToolCallingChatModel
	tools         *tools.Registry
	maxIterations int
	onStep        func(ctx context.Context, sessionID string, step StepData)
}

// NewNativeReActLoop creates a ReAct loop with native Eino tool calling.
func NewNativeReActLoop(m model.ToolCallingChatModel, registry *tools.Registry, maxIterations int) *NativeReActLoop {
	return &NativeReActLoop{
		model:         m,
		tools:         registry,
		maxIterations: maxIterations,
	}
}

// OnStep sets the step callback.
func (n *NativeReActLoop) OnStep(fn func(ctx context.Context, sessionID string, step StepData)) {
	n.onStep = fn
}

// Run executes the ReAct loop using native tool calling.
func (n *NativeReActLoop) Run(ctx context.Context, sessionID, userMsg string) ([]Event, error) {
	var events []Event

	// Build tool infos from registry
	_, toolInfos := convertRegistryTools(n.tools)

	// Bind tools to model
	boundModel, err := n.model.WithTools(toolInfos)
	if err != nil {
		// Fall back to unbound model
		boundModel = n.model
	}

	// Build initial messages
	systemPrompt := fmt.Sprintf(`You are a helpful coding assistant. You have access to tools to read, search, and modify code.
When you have completed the task, respond with a summary of what was accomplished.
Do not call tools unnecessarily — if you have enough information to answer, just respond.

IMPORTANT: When using tools, use the project path as the working directory for commands and as the base for file paths.
The user's project path will be provided in their message if available.`)

	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(userMsg),
	}

	// Tool name -> tool mapping
	toolMap := make(map[string]*tools.Tool)
	for _, t := range n.tools.List() {
		toolMap[t.Name] = t
	}
	// Eino tool name -> registry tool name mapping
	einoToolMap := make(map[string]*tools.Tool)
	registryList := n.tools.List()
	for i, info := range toolInfos {
		if i < len(registryList) {
			einoToolMap[info.Name] = registryList[i]
		}
	}

	for i := 0; i < n.maxIterations; i++ {
		// Call model
		resp, err := boundModel.Generate(ctx, messages)
		if err != nil {
			events = append(events, Event{Type: "error", Content: fmt.Sprintf("LLM error: %v", err)})
			events = append(events, Event{Type: "done", Content: "Error occurred during processing."})
			return events, nil
		}

		// Check for tool calls in the response
		if len(resp.ToolCalls) == 0 {
			// No tool calls — this is the final response
			events = append(events, Event{Type: "done", Content: resp.Content})
			return events, nil
		}

		// Process tool calls
		// Add assistant message with tool calls to history
		messages = append(messages, resp)

		for _, tc := range resp.ToolCalls {
			toolName := tc.Function.Name

			// Emit action event
			actionJSON, _ := json.Marshal(map[string]any{
				"tool_name": toolName,
				"args":      tc.Function.Arguments,
			})
			events = append(events, Event{Type: "action", Content: string(actionJSON)})

			// Find the tool
			t, ok := einoToolMap[toolName]
			if !ok {
				// Try direct name match
				t, ok = toolMap[toolName]
			}
			if !ok {
				errMsg := fmt.Sprintf("Tool '%s' not found.", toolName)
				events = append(events, Event{Type: "tool_output", Content: errMsg})
				messages = append(messages, schema.ToolMessage(errMsg, tc.ID, schema.WithToolName(toolName)))
				continue
			}

			// Execute tool
			var args map[string]any
			if tc.Function.Arguments != "" {
				json.Unmarshal([]byte(tc.Function.Arguments), &args)
			}
			if args == nil {
				args = make(map[string]any)
			}

			// Unwrap double-wrapped args: {"args": {"key": "val"}} → {"key": "val"}
			if len(args) == 1 {
				if inner, ok := args["args"]; ok {
					if innerMap, ok := inner.(map[string]any); ok {
						args = innerMap
					}
				}
			}

			result, err := t.Execute(ctx, args)
			if err != nil {
				errMsg := fmt.Sprintf("Tool error: %v", err)
				events = append(events, Event{Type: "tool_output", Content: errMsg})
				messages = append(messages, schema.ToolMessage(errMsg, tc.ID, schema.WithToolName(toolName)))
				continue
			}

			output := result.Output
			if !result.Success {
				output = fmt.Sprintf("Tool failed: %s", output)
			}
			events = append(events, Event{Type: "tool_output", Content: output})

			// Add tool result to messages
			messages = append(messages, schema.ToolMessage(output, tc.ID, schema.WithToolName(toolName)))

			// Call onStep callback
			if n.onStep != nil {
				n.onStep(ctx, sessionID, StepData{
					StepNumber:  i,
					Thought:     resp.Content,
					Action:      toolName,
					ActionInput: args,
					Observation: output,
				})
			}
		}
	}

	// Max iterations reached
	events = append(events, Event{
		Type:    "done",
		Content: "Reached maximum iterations. Processing stopped.",
	})
	return events, nil
}

// convertRegistryTools converts registry tools to Eino-compatible format.
func convertRegistryTools(registry *tools.Registry) ([]*einoToolAdapter, []*schema.ToolInfo) {
	registryTools := registry.List()
	adapters := make([]*einoToolAdapter, len(registryTools))
	infos := make([]*schema.ToolInfo, len(registryTools))

	for i, t := range registryTools {
		adapters[i] = &einoToolAdapter{tool: t}
		infos[i] = &schema.ToolInfo{
			Name: t.Name,
			Desc: t.Description,
			ParamsOneOf: schema.NewParamsOneOfByParams(toolParams(t.Name)),
		}
	}

	return adapters, infos
}

// toolParams returns the parameter definitions for each tool so the LLM
// generates properly structured arguments instead of a single wrapper object.
func toolParams(name string) map[string]*schema.ParameterInfo {
	switch name {
	case "read_file":
		return map[string]*schema.ParameterInfo{
			"path":       {Type: "string", Desc: "Absolute file path", Required: true},
			"start_line": {Type: "integer", Desc: "Start line (0-based, inclusive). 0 = beginning"},
			"end_line":   {Type: "integer", Desc: "End line (0-based, exclusive). 0 = end of file"},
		}
	case "search_files":
		return map[string]*schema.ParameterInfo{
			"directory": {Type: "string", Desc: "Directory to search in", Required: true},
			"pattern":   {Type: "string", Desc: "Regex pattern to search for", Required: true},
			"file_glob": {Type: "string", Desc: "File glob filter, e.g. \"*.go\""},
		}
	case "patch_file":
		return map[string]*schema.ParameterInfo{
			"file_path":     {Type: "string", Desc: "File to patch", Required: true},
			"unified_diff":  {Type: "string", Desc: "Unified diff to apply", Required: true},
		}
	case "run_command":
		return map[string]*schema.ParameterInfo{
			"command":         {Type: "string", Desc: "Shell command to execute", Required: true},
			"working_dir":     {Type: "string", Desc: "Working directory for the command"},
			"timeout_seconds": {Type: "integer", Desc: "Timeout in seconds (max 30)"},
		}
	default:
		return map[string]*schema.ParameterInfo{
			"args": {Type: "object", Desc: "Tool arguments"},
		}
	}
}

// einoToolAdapter wraps a tools.Tool for Eino compatibility.
type einoToolAdapter struct {
	tool *tools.Tool
}
