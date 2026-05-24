package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	pb "ai-coding-agent/proto"
)

// StepsClient wraps the Agent service gRPC client for fetching steps.
type StepsClient struct {
	client pb.AgentServiceClient
}

// NewStepsClient creates a new StepsClient.
func NewStepsClient(client pb.AgentServiceClient) *StepsClient {
	return &StepsClient{client: client}
}

// HandleGetSteps handles GET /api/sessions/{id}/steps.
// It calls the Agent service's GetSteps RPC and returns the steps as JSON.
func (sc *StepsClient) HandleGetSteps(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		http.Error(w, `{"error":"session id required"}`, http.StatusBadRequest)
		return
	}

	resp, err := sc.client.GetSteps(r.Context(), &pb.GetStepsRequest{
		SessionId: sessionID,
	})
	if err != nil {
		log.Printf("GetSteps RPC error: %v", err)
		http.Error(w, `{"error":"failed to get steps"}`, http.StatusInternalServerError)
		return
	}

	if !resp.Success {
		http.Error(w, `{"error":"`+resp.Error+`"}`, http.StatusInternalServerError)
		return
	}

	steps := make([]map[string]any, len(resp.Steps))
	for i, s := range resp.Steps {
		steps[i] = map[string]any{
			"step_number":  s.StepNumber,
			"thought":      s.Thought,
			"action":       s.Action,
			"action_input": json.RawMessage(s.ActionInput),
			"observation":  s.Observation,
			"created_at":   s.CreatedAt,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"steps":   steps,
		"success": true,
	})
}
