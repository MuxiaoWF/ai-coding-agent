package codeintel

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "ai-coding-agent/proto"
	"ai-coding-agent/services/agent/internal/tools"
)

// Client wraps the Code Intelligence service gRPC client and
// registers code intel tools into the agent's tool registry.
type Client struct {
	conn   *grpc.ClientConn
	client pb.CodeIntelServiceClient
}

// NewClient dials the Code Intelligence service at addr.
func NewClient(addr string) (*Client, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial codeintel service: %w", err)
	}
	return &Client{
		conn:   conn,
		client: pb.NewCodeIntelServiceClient(conn),
	}, nil
}

// Close closes the underlying gRPC connection.
func (c *Client) Close() error {
	return c.conn.Close()
}

// RegisterTools registers code intel tools into the given registry.
func (c *Client) RegisterTools(registry *tools.Registry) {
	registry.Register(&tools.Tool{
		Name:        "index_file",
		Description: "Index a code file for symbol extraction. Args: file_path (string), content (string), language (string: 'go' or 'python')",
		Execute:     c.makeIndexFileTool(),
	})
	registry.Register(&tools.Tool{
		Name:        "find_symbol",
		Description: "Find symbols by name in the code index. Args: name (string), project_path (string, optional)",
		Execute:     c.makeFindSymbolTool(),
	})
	registry.Register(&tools.Tool{
		Name:        "search_code",
		Description: "Search code by keyword using BM25. Args: query (string), project_path (string, optional), file_glob (string, optional)",
		Execute:     c.makeSearchCodeTool(),
	})
	registry.Register(&tools.Tool{
		Name:        "semantic_search",
		Description: "Search code by semantic similarity using embeddings. Args: query (string), project_path (string, optional), top_k (number, optional, default 10)",
		Execute:     c.makeSemanticSearchTool(),
	})
}

// makeIndexFileTool returns a tool function that calls the remote IndexFile RPC.
func (c *Client) makeIndexFileTool() func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
		filePath, _ := args["file_path"].(string)
		content, _ := args["content"].(string)
		language, _ := args["language"].(string)
		if filePath == "" || content == "" || language == "" {
			return &tools.ToolResult{Output: "file_path, content, and language are required", Success: false}, nil
		}

		resp, err := c.client.IndexFile(ctx, &pb.IndexFileRequest{
			FilePath: filePath,
			Content:  content,
			Language: language,
		})
		if err != nil {
			return nil, fmt.Errorf("IndexFile RPC: %w", err)
		}
		if !resp.Success {
			return &tools.ToolResult{Output: resp.Error, Success: false}, nil
		}

		symbols := make([]map[string]any, len(resp.Symbols))
		for i, s := range resp.Symbols {
			symbols[i] = map[string]any{
				"name":         s.Name,
				"kind":         s.Kind,
				"file_path":    s.FilePath,
				"line_start":   s.LineStart,
				"line_end":     s.LineEnd,
				"signature":    s.Signature,
				"package_name": s.PackageName,
			}
		}
		jsonBytes, _ := json.Marshal(symbols)
		return &tools.ToolResult{Output: string(jsonBytes), Success: true}, nil
	}
}

// makeFindSymbolTool returns a tool function that calls the remote FindSymbol RPC.
func (c *Client) makeFindSymbolTool() func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
		name, _ := args["name"].(string)
		if name == "" {
			return &tools.ToolResult{Output: "name is required", Success: false}, nil
		}

		req := &pb.FindSymbolRequest{Name: name}
		if v, ok := args["project_path"]; ok {
			req.ProjectPath, _ = v.(string)
		}

		resp, err := c.client.FindSymbol(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("FindSymbol RPC: %w", err)
		}
		if !resp.Success {
			return &tools.ToolResult{Output: resp.Error, Success: false}, nil
		}

		symbols := make([]map[string]any, len(resp.Symbols))
		for i, s := range resp.Symbols {
			symbols[i] = map[string]any{
				"name":         s.Name,
				"kind":         s.Kind,
				"file_path":    s.FilePath,
				"line_start":   s.LineStart,
				"line_end":     s.LineEnd,
				"signature":    s.Signature,
				"package_name": s.PackageName,
			}
		}
		jsonBytes, _ := json.Marshal(symbols)
		return &tools.ToolResult{Output: string(jsonBytes), Success: true}, nil
	}
}

// makeSearchCodeTool returns a tool function that calls the remote SearchCode RPC.
func (c *Client) makeSearchCodeTool() func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
		query, _ := args["query"].(string)
		if query == "" {
			return &tools.ToolResult{Output: "query is required", Success: false}, nil
		}

		req := &pb.SearchCodeRequest{Query: query}
		if v, ok := args["project_path"]; ok {
			req.ProjectPath, _ = v.(string)
		}
		if v, ok := args["file_glob"]; ok {
			req.FileGlob, _ = v.(string)
		}

		resp, err := c.client.SearchCode(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("SearchCode RPC: %w", err)
		}
		if !resp.Success {
			return &tools.ToolResult{Output: resp.Error, Success: false}, nil
		}

		results := make([]map[string]any, len(resp.Results))
		for i, r := range resp.Results {
			results[i] = map[string]any{
				"file_path":    r.FilePath,
				"line_number":  r.LineNumber,
				"line_content": r.LineContent,
				"score":        r.Score,
			}
		}
		jsonBytes, _ := json.Marshal(results)
		return &tools.ToolResult{Output: string(jsonBytes), Success: true}, nil
	}
}

// makeSemanticSearchTool returns a tool function that calls the remote SemanticSearch RPC.
func (c *Client) makeSemanticSearchTool() func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*tools.ToolResult, error) {
		query, _ := args["query"].(string)
		if query == "" {
			return &tools.ToolResult{Output: "query is required", Success: false}, nil
		}

		req := &pb.SemanticSearchRequest{Query: query}
		if v, ok := args["project_path"]; ok {
			req.ProjectPath, _ = v.(string)
		}
		if v, ok := args["top_k"]; ok {
			if f, ok := v.(float64); ok {
				req.TopK = int32(f)
			}
		}

		resp, err := c.client.SemanticSearch(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("SemanticSearch RPC: %w", err)
		}
		if !resp.Success {
			return &tools.ToolResult{Output: resp.Error, Success: false}, nil
		}

		results := make([]map[string]any, len(resp.Results))
		for i, r := range resp.Results {
			results[i] = map[string]any{
				"file_path":   r.FilePath,
				"chunk_index": r.ChunkIndex,
				"chunk_text":  r.ChunkText,
				"score":       r.Score,
			}
		}
		jsonBytes, _ := json.Marshal(results)
		return &tools.ToolResult{Output: string(jsonBytes), Success: true}, nil
	}
}
