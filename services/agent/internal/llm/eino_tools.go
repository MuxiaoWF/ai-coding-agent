package llm

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"ai-coding-agent/services/agent/internal/tools"
)

// EinoTool wraps a tools.Tool as an Eino tool.BaseTool.
type EinoTool struct {
	name        string
	description string
	execute     func(ctx context.Context, args map[string]any) (*tools.ToolResult, error)
}

// NewEinoTool creates an Eino-compatible tool from a registry tool.
func NewEinoTool(t *tools.Tool) *EinoTool {
	return &EinoTool{
		name:        t.Name,
		description: t.Description,
		execute:     t.Execute,
	}
}

// Info returns the tool metadata for the LLM.
func (t *EinoTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: t.name,
		Desc: t.description,
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"args": {
				Type: "object",
				Desc: "Tool arguments as key-value pairs",
			},
		}),
	}, nil
}

// Run executes the tool with the given input.
// Eino passes tool arguments as a JSON-marshaled string.
func (t *EinoTool) Run(ctx context.Context, input string) (string, error) {
	var args map[string]any
	if input != "" && input != "{}" {
		if err := json.Unmarshal([]byte(input), &args); err != nil {
			return "", fmt.Errorf("failed to parse tool args: %w", err)
		}
	}
	if args == nil {
		args = make(map[string]any)
	}

	result, err := t.execute(ctx, args)
	if err != nil {
		return "", err
	}

	output := result.Output
	if !result.Success {
		output = fmt.Sprintf("Tool failed: %s", output)
	}
	return output, nil
}

// ConvertRegistryTools converts a tool registry to Eino-compatible tools.
func ConvertRegistryTools(registry *tools.Registry) ([]tool.BaseTool, []*schema.ToolInfo) {
	registryTools := registry.List()
	einoTools := make([]tool.BaseTool, len(registryTools))
	toolInfos := make([]*schema.ToolInfo, len(registryTools))

	for i, t := range registryTools {
		et := NewEinoTool(t)
		einoTools[i] = et
		info, _ := et.Info(context.Background())
		toolInfos[i] = info
	}

	return einoTools, toolInfos
}
