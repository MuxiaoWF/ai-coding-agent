package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	pb "ai-coding-agent/proto"
)

// ValidationClient wraps the Validation service gRPC client.
type ValidationClient struct {
	client pb.ValidationServiceClient
}

// NewValidationClient creates a new ValidationClient.
func NewValidationClient(client pb.ValidationServiceClient) *ValidationClient {
	return &ValidationClient{client: client}
}

// HandleValidate handles POST /api/sessions/{id}/validate.
// It calls the Validation service's Validate RPC and returns the results as JSON.
func (vc *ValidationClient) HandleValidate(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		http.Error(w, `{"error":"session id required"}`, http.StatusBadRequest)
		return
	}

	// For now, validate with empty project path — the validation service
	// will run checks on the current working directory.
	resp, err := vc.client.Validate(r.Context(), &pb.ValidateRequest{
		ProjectPath: ".",
		Language:    "go",
	})
	if err != nil {
		log.Printf("Validate RPC error: %v", err)
		http.Error(w, `{"error":"validation failed"}`, http.StatusInternalServerError)
		return
	}

	// Convert proto response to JSON
	results := map[string]any{
		"success":  resp.Success,
		"tests":    convertTestResult(resp.Tests),
		"lint":     convertLintResults(resp.Lint),
		"types":    convertTypeCheckResult(resp.TypeCheck),
		"security": convertSecurityIssues(resp.Security),
		"review":   convertReviewComments(resp.Review),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func convertTestResult(t *pb.TestResult) map[string]any {
	if t == nil {
		return nil
	}
	return map[string]any{
		"passed":        t.Passed,
		"total":         t.Total,
		"passed_count":  t.PassedCount,
		"failed_count":  t.FailedCount,
		"skipped_count": t.SkippedCount,
		"duration_ms":   t.DurationMs,
		"output":        t.Output,
	}
}

func convertLintResults(results []*pb.LintResult) []map[string]any {
	out := make([]map[string]any, len(results))
	for i, r := range results {
		out[i] = map[string]any{
			"file":     r.File,
			"line":     r.Line,
			"column":   r.Column,
			"severity": r.Severity,
			"message":  r.Message,
			"rule":     r.Rule,
		}
	}
	return out
}

func convertTypeCheckResult(t *pb.TypeCheckResult) map[string]any {
	if t == nil {
		return nil
	}
	errors := make([]map[string]any, len(t.Errors))
	for i, e := range t.Errors {
		errors[i] = map[string]any{
			"file":    e.File,
			"line":    e.Line,
			"message": e.Message,
		}
	}
	return map[string]any{
		"passed": t.Passed,
		"errors": errors,
	}
}

func convertSecurityIssues(issues []*pb.SecurityIssue) []map[string]any {
	out := make([]map[string]any, len(issues))
	for i, s := range issues {
		out[i] = map[string]any{
			"file":        s.File,
			"line":        s.Line,
			"severity":    s.Severity,
			"rule_id":     s.RuleId,
			"description": s.Description,
		}
	}
	return out
}

func convertReviewComments(comments []*pb.ReviewComment) []map[string]any {
	out := make([]map[string]any, len(comments))
	for i, c := range comments {
		out[i] = map[string]any{
			"file":     c.File,
			"line":     c.Line,
			"severity": c.Severity,
			"comment":  c.Comment,
		}
	}
	return out
}
