package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	pb "ai-coding-agent/proto"

	"github.com/go-chi/chi/v5"
)

// ToolsClient wraps the gRPC ToolService client for REST endpoints.
type ToolsClient struct {
	client pb.ToolServiceClient
}

// NewToolsClient creates a new ToolsClient.
func NewToolsClient(client pb.ToolServiceClient) *ToolsClient {
	return &ToolsClient{client: client}
}

// HandleListDirectory handles GET /api/files?path=...
func (c *ToolsClient) HandleListDirectory(w http.ResponseWriter, r *http.Request) {
	dirPath := r.URL.Query().Get("path")
	if dirPath == "" {
		http.Error(w, "path parameter required", http.StatusBadRequest)
		return
	}

	resp, err := c.client.ListDirectory(context.Background(), &pb.ListDirectoryRequest{Path: dirPath})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type fileEntry struct {
		Name  string `json:"name"`
		Path  string `json:"path"`
		IsDir bool   `json:"isDir"`
	}
	type response struct {
		Entries []fileEntry `json:"entries"`
		Success bool        `json:"success"`
		Error   string      `json:"error,omitempty"`
	}

	out := response{Success: resp.GetSuccess(), Error: resp.GetError()}
	for _, e := range resp.GetEntries() {
		out.Entries = append(out.Entries, fileEntry{
			Name:  e.GetName(),
			Path:  e.GetPath(),
			IsDir: e.GetIsDir(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// HandleReadFile handles GET /api/file?path=...
func (c *ToolsClient) HandleReadFile(w http.ResponseWriter, r *http.Request) {
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		http.Error(w, "path parameter required", http.StatusBadRequest)
		return
	}

	resp, err := c.client.ReadFile(context.Background(), &pb.ReadFileRequest{Path: filePath})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content":    resp.GetContent(),
		"totalLines": resp.GetTotalLines(),
		"success":    resp.GetSuccess(),
		"error":      resp.GetError(),
	})
}

// HandleReadFileByPath handles GET /api/files/read/{path} where path can contain slashes.
func (c *ToolsClient) HandleReadFileByPath(w http.ResponseWriter, r *http.Request) {
	filePath, _ := url.PathUnescape(chi.URLParam(r, "*"))
	if filePath == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}

	resp, err := c.client.ReadFile(context.Background(), &pb.ReadFileRequest{Path: filePath})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content":    resp.GetContent(),
		"totalLines": resp.GetTotalLines(),
		"success":    resp.GetSuccess(),
		"error":      resp.GetError(),
	})
}

// HandleListDirByPath handles GET /api/files/list/{path} where path can contain slashes.
func (c *ToolsClient) HandleListDirByPath(w http.ResponseWriter, r *http.Request) {
	dirPath, _ := url.PathUnescape(chi.URLParam(r, "*"))
	if dirPath == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}

	resp, err := c.client.ListDirectory(context.Background(), &pb.ListDirectoryRequest{Path: dirPath})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type fileEntry struct {
		Name  string `json:"name"`
		Path  string `json:"path"`
		IsDir bool   `json:"isDir"`
	}
	type response struct {
		Entries []fileEntry `json:"entries"`
		Success bool        `json:"success"`
		Error   string      `json:"error,omitempty"`
	}

	out := response{Success: resp.GetSuccess(), Error: resp.GetError()}
	for _, e := range resp.GetEntries() {
		out.Entries = append(out.Entries, fileEntry{
			Name:  e.GetName(),
			Path:  e.GetPath(),
			IsDir: e.GetIsDir(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
