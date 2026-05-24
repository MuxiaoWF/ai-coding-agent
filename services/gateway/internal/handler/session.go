package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

// CreateSession — creates a new session, returns JSON {"session_id": "uuid", "project_path": "..."}
func CreateSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectPath string `json:"project_path"`
	}
	// Ignore parse errors — project_path is optional
	_ = json.NewDecoder(r.Body).Decode(&req)

	sessionID := uuid.New().String()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"session_id":   sessionID,
		"project_path": req.ProjectPath,
	})
}
