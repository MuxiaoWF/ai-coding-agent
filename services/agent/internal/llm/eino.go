package llm

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	claudemodel "github.com/cloudwego/eino-ext/components/model/claude"
	openaimodel "github.com/cloudwego/eino-ext/components/model/openai"
	qwenmodel "github.com/cloudwego/eino-ext/components/model/qwen"

	"ai-coding-agent/services/agent/internal/react"
)

// EinoClient implements react.LLMClient using Eino's ToolCallingChatModel.
type EinoClient struct {
	model model.ToolCallingChatModel
}

// New creates a new EinoClient. provider must be "openai", "claude", or "bailian".
// If modelName is empty, a sensible default is used per provider.
func New(ctx context.Context, provider, apiKey, modelName string) (*EinoClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("llm: API key is required")
	}

	switch provider {
	case "openai":
		if modelName == "" {
			modelName = "gpt-4o"
		}
		cfg := &openaimodel.ChatModelConfig{
			APIKey: apiKey,
			Model:  modelName,
		}
		m, err := openaimodel.NewChatModel(ctx, cfg)
		if err != nil {
			return nil, fmt.Errorf("llm: failed to create openai model: %w", err)
		}
		return &EinoClient{model: m}, nil

	case "claude":
		if modelName == "" {
			modelName = "claude-sonnet-4-20250514"
		}
		cfg := &claudemodel.Config{
			APIKey:    apiKey,
			Model:     modelName,
			MaxTokens: 4096,
		}
		m, err := claudemodel.NewChatModel(ctx, cfg)
		if err != nil {
			return nil, fmt.Errorf("llm: failed to create claude model: %w", err)
		}
		return &EinoClient{model: m}, nil

	case "bailian":
		if modelName == "" {
			modelName = "qwen-plus"
		}
		maxTokens := 4096
		cfg := &qwenmodel.ChatModelConfig{
			BaseURL:   "https://dashscope.aliyuncs.com/compatible-mode/v1",
			APIKey:    apiKey,
			Model:     modelName,
			MaxTokens: &maxTokens,
		}
		m, err := qwenmodel.NewChatModel(ctx, cfg)
		if err != nil {
			return nil, fmt.Errorf("llm: failed to create bailian model: %w", err)
		}
		return &EinoClient{model: m}, nil

	default:
		return nil, fmt.Errorf("llm: unsupported provider %q (must be \"openai\", \"claude\", or \"bailian\")", provider)
	}
}

// Chat implements react.LLMClient. It converts react messages to Eino schema
// messages, calls the underlying model, and returns the text content.
func (c *EinoClient) Chat(ctx context.Context, messages []react.Message) (string, error) {
	einoMsgs := toEinoMessages(messages)
	resp, err := c.model.Generate(ctx, einoMsgs)
	if err != nil {
		return "", fmt.Errorf("llm: generate failed: %w", err)
	}
	return resp.Content, nil
}

// Model returns the underlying Eino model for native tool calling.
func (c *EinoClient) Model() model.ToolCallingChatModel {
	return c.model
}

// GenerateWithTools calls the model with tool binding and returns the raw response.
func (c *EinoClient) GenerateWithTools(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	resp, err := c.model.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("llm: generate with tools failed: %w", err)
	}
	return resp, nil
}

// toEinoMessages converts react.Message slices into Eino schema.Message slices.
func toEinoMessages(messages []react.Message) []*schema.Message {
	result := make([]*schema.Message, 0, len(messages))
	for _, m := range messages {
		switch m.Role {
		case "system":
			result = append(result, schema.SystemMessage(m.Content))
		case "user":
			result = append(result, schema.UserMessage(m.Content))
		case "assistant":
			result = append(result, schema.AssistantMessage(m.Content, nil))
		}
	}
	return result
}
