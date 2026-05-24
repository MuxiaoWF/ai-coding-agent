package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "ai-coding-agent/proto"
)

// GRPCToolClient wraps the Tool Execution service gRPC client and
// registers tools into the agent's tool registry.
type GRPCToolClient struct {
	conn   *grpc.ClientConn
	client pb.ToolServiceClient
}

// NewGRPCToolClient dials the Tool Execution service at addr.
func NewGRPCToolClient(addr string) (*GRPCToolClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial tool service: %w", err)
	}
	return &GRPCToolClient{
		conn:   conn,
		client: pb.NewToolServiceClient(conn),
	}, nil
}

// Close closes the underlying gRPC connection.
func (c *GRPCToolClient) Close() error {
	return c.conn.Close()
}

// RegisterTools registers all remote tools into the given registry.
func (c *GRPCToolClient) RegisterTools(registry *Registry) {
	registry.Register(&Tool{
		Name:        "read_file",
		Description: "Read contents of a file. Args: path (string), start_line (int, optional), end_line (int, optional)",
		Execute:     c.makeReadFileTool(),
	})
	registry.Register(&Tool{
		Name:        "search_files",
		Description: "Search for patterns in files. Args: directory (string), pattern (string regex), file_glob (string, optional)",
		Execute:     c.makeSearchFilesTool(),
	})
	registry.Register(&Tool{
		Name:        "patch_file",
		Description: "Apply a unified diff to a file. Args: file_path (string), unified_diff (string)",
		Execute:     c.makePatchFileTool(),
	})
	registry.Register(&Tool{
		Name:        "run_command",
		Description: "Execute a shell command. Args: command (string), working_dir (string), timeout_seconds (int, optional, max 30)",
		Execute:     c.makeRunCommandTool(),
	})
}

// makeReadFileTool returns a tool function that calls the remote ReadFile RPC.
func (c *GRPCToolClient) makeReadFileTool() func(ctx context.Context, args map[string]any) (*ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*ToolResult, error) {
		path, _ := args["path"].(string)
		if path == "" {
			return &ToolResult{Output: "path is required", Success: false}, nil
		}

		req := &pb.ReadFileRequest{Path: path}
		if v, ok := args["start_line"]; ok {
			req.StartLine = int32(toFloat64(v))
		}
		if v, ok := args["end_line"]; ok {
			req.EndLine = int32(toFloat64(v))
		}

		resp, err := c.client.ReadFile(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("ReadFile RPC: %w", err)
		}
		if !resp.Success {
			return &ToolResult{Output: resp.Error, Success: false}, nil
		}
		return &ToolResult{Output: resp.Content, Success: true}, nil
	}
}

// makeSearchFilesTool returns a tool function that calls the remote SearchFiles RPC.
func (c *GRPCToolClient) makeSearchFilesTool() func(ctx context.Context, args map[string]any) (*ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*ToolResult, error) {
		directory, _ := args["directory"].(string)
		pattern, _ := args["pattern"].(string)
		if directory == "" || pattern == "" {
			return &ToolResult{Output: "directory and pattern are required", Success: false}, nil
		}

		req := &pb.SearchFilesRequest{
			Directory: directory,
			Pattern:   pattern,
		}
		if v, ok := args["file_glob"]; ok {
			req.FileGlob, _ = v.(string)
		}

		resp, err := c.client.SearchFiles(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("SearchFiles RPC: %w", err)
		}
		if !resp.Success {
			return &ToolResult{Output: resp.Error, Success: false}, nil
		}

		results := make([]map[string]any, len(resp.Results))
		for i, r := range resp.Results {
			results[i] = map[string]any{
				"file_path":    r.FilePath,
				"line_number":  r.LineNumber,
				"line_content": r.LineContent,
			}
		}
		jsonBytes, _ := json.Marshal(results)
		return &ToolResult{Output: string(jsonBytes), Success: true}, nil
	}
}

// makePatchFileTool returns a tool function that calls the remote PatchFile RPC.
func (c *GRPCToolClient) makePatchFileTool() func(ctx context.Context, args map[string]any) (*ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*ToolResult, error) {
		filePath, _ := args["file_path"].(string)
		unifiedDiff, _ := args["unified_diff"].(string)
		if filePath == "" || unifiedDiff == "" {
			return &ToolResult{Output: "file_path and unified_diff are required", Success: false}, nil
		}

		resp, err := c.client.PatchFile(ctx, &pb.PatchFileRequest{
			FilePath:    filePath,
			UnifiedDiff: unifiedDiff,
		})
		if err != nil {
			return nil, fmt.Errorf("PatchFile RPC: %w", err)
		}
		if !resp.Success {
			return &ToolResult{Output: resp.Error, Success: false}, nil
		}
		return &ToolResult{Output: resp.AppliedDiff, Success: true}, nil
	}
}

// makeRunCommandTool returns a tool function that calls the remote RunCommand RPC.
func (c *GRPCToolClient) makeRunCommandTool() func(ctx context.Context, args map[string]any) (*ToolResult, error) {
	return func(ctx context.Context, args map[string]any) (*ToolResult, error) {
		command, _ := args["command"].(string)
		workingDir, _ := args["working_dir"].(string)
		timeoutSeconds, _ := args["timeout_seconds"].(float64)

		resp, err := c.client.RunCommand(ctx, &pb.RunCommandRequest{
			Command:        command,
			WorkingDir:     workingDir,
			TimeoutSeconds: int32(timeoutSeconds),
		})
		if err != nil {
			return nil, err
		}
		if !resp.Success {
			return &ToolResult{Output: "Error: " + resp.Error + "\nStderr: " + resp.Stderr, Success: false}, nil
		}
		output := resp.Stdout
		if resp.Stderr != "" {
			output += "\nStderr: " + resp.Stderr
		}
		return &ToolResult{Output: output, Success: true}, nil
	}
}

// toFloat64 converts a numeric value from JSON unmarshaling to float64.
func toFloat64(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int32:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}
