package tools

import (
	"context"
	"fmt"
	"strings"
)

// ToolResult holds the result of a tool execution.
type ToolResult struct {
	Output  string
	Success bool
}

// Tool represents a tool that can be invoked by the agent.
type Tool struct {
	Name        string
	Description string
	Execute     func(ctx context.Context, args map[string]any) (*ToolResult, error)
}

// Registry manages a collection of tools.
type Registry struct {
	tools map[string]*Tool
}

// NewRegistry creates a new empty tool registry.
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]*Tool),
	}
}

// Register adds a tool to the registry.
func (r *Registry) Register(t *Tool) {
	r.tools[t.Name] = t
}

// Get retrieves a tool by name.
func (r *Registry) Get(name string) (*Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// List returns all registered tools.
func (r *Registry) List() []*Tool {
	result := make([]*Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}

// ToolDescriptions returns a formatted string of all tool descriptions,
// suitable for inclusion in an LLM system prompt.
func (r *Registry) ToolDescriptions() string {
	if len(r.tools) == 0 {
		return "No tools available."
	}
	var sb strings.Builder
	for _, t := range r.tools {
		fmt.Fprintf(&sb, "- %s: %s\n", t.Name, t.Description)
	}
	return sb.String()
}
