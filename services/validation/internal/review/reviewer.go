package review

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	claudemodel "github.com/cloudwego/eino-ext/components/model/claude"
	openaimodel "github.com/cloudwego/eino-ext/components/model/openai"
	qwenmodel "github.com/cloudwego/eino-ext/components/model/qwen"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Comment represents a single code review comment.
type Comment struct {
	File     string `json:"file"`
	Line     int32  `json:"line"`
	Severity string `json:"severity"` // "error", "warning", "suggestion"
	Comment  string `json:"comment"`
}

// Reviewer uses an LLM to review code diffs.
type Reviewer struct {
	model   model.ToolCallingChatModel
	timeout time.Duration
}

// New creates a Reviewer using the configured LLM provider.
// Reads LLM_PROVIDER, LLM_API_KEY, LLM_MODEL from environment.
func New(ctx context.Context) (*Reviewer, error) {
	provider := os.Getenv("LLM_PROVIDER")
	if provider == "" {
		provider = "openai"
	}
	apiKey := os.Getenv("LLM_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("review: LLM_API_KEY not set")
	}
	modelName := os.Getenv("LLM_MODEL")

	var m model.ToolCallingChatModel
	var err error

	switch provider {
	case "openai":
		if modelName == "" {
			modelName = "gpt-4o"
		}
		m, err = openaimodel.NewChatModel(ctx, &openaimodel.ChatModelConfig{
			APIKey: apiKey,
			Model:  modelName,
		})
	case "claude":
		if modelName == "" {
			modelName = "claude-sonnet-4-20250514"
		}
		m, err = claudemodel.NewChatModel(ctx, &claudemodel.Config{
			APIKey:    apiKey,
			Model:     modelName,
			MaxTokens: 4096,
		})
	case "bailian":
		if modelName == "" {
			modelName = "qwen-plus"
		}
		maxTokens := 4096
		m, err = qwenmodel.NewChatModel(ctx, &qwenmodel.ChatModelConfig{
			BaseURL:   "https://dashscope.aliyuncs.com/compatible-mode/v1",
			APIKey:    apiKey,
			Model:     modelName,
			MaxTokens: &maxTokens,
		})
	default:
		return nil, fmt.Errorf("review: unsupported provider %q", provider)
	}
	if err != nil {
		return nil, fmt.Errorf("review: failed to create model: %w", err)
	}

	return &Reviewer{model: m, timeout: 120 * time.Second}, nil
}

const systemPrompt = `You are a senior code reviewer. Analyze the provided diff and identify issues.
Focus on: bugs, security vulnerabilities, performance problems, code style violations.
Return a JSON array of review comments. Each comment has:
- "file": the file path
- "line": the line number (approximate if needed)
- "severity": "error", "warning", or "suggestion"
- "comment": a concise description of the issue

If there are no issues, return an empty array: []
Return ONLY valid JSON, no markdown fences or explanation.`

// Review analyzes a code diff and returns review comments.
func (r *Reviewer) Review(ctx context.Context, diff, projectPath, language string) ([]Comment, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	userMsg := fmt.Sprintf("Review this %s code diff:\n\n%s", language, diff)
	if projectPath != "" {
		userMsg = fmt.Sprintf("Project: %s\n\n%s", projectPath, userMsg)
	}

	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(userMsg),
	}

	resp, err := r.model.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("review: LLM call failed: %w", err)
	}

	comments, err := parseReviewResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("review: failed to parse response: %w", err)
	}
	return comments, nil
}

// parseReviewResponse extracts review comments from the LLM response.
func parseReviewResponse(content string) ([]Comment, error) {
	// Try to find JSON array in the response
	start := -1
	for i, c := range content {
		if c == '[' {
			start = i
			break
		}
	}
	if start == -1 {
		// No array found, assume no issues
		return nil, nil
	}

	end := -1
	for i := len(content) - 1; i >= start; i-- {
		if content[i] == ']' {
			end = i + 1
			break
		}
	}
	if end == -1 {
		return nil, fmt.Errorf("no closing bracket found in response")
	}

	var comments []Comment
	if err := json.Unmarshal([]byte(content[start:end]), &comments); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return comments, nil
}
