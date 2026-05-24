package router

import (
	"encoding/json"
	"net/http"

	"ai-coding-agent/services/gateway/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// New creates a new HTTP router with all routes configured.
// validationClient and toolsClient may be nil if the corresponding service is unavailable.
func New(wsHandler *handler.WSHandler, validationClient *handler.ValidationClient, stepsClient *handler.StepsClient, toolsClient *handler.ToolsClient) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	// CORS middleware for local dev
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	// Routes
	r.Post("/api/sessions", handler.CreateSession)
	r.Get("/ws", wsHandler.HandleWS)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Validation route — only available when the validation service is connected
	if validationClient != nil {
		r.Post("/api/sessions/{id}/validate", validationClient.HandleValidate)
	}

	// Steps route
	r.Get("/api/sessions/{id}/steps", stepsClient.HandleGetSteps)

	// File routes — only available when the tools service is connected
	if toolsClient != nil {
		r.Get("/api/files/list/*", toolsClient.HandleListDirByPath)
		r.Get("/api/files/read/*", toolsClient.HandleReadFileByPath)
	}

	return r
}
