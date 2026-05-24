package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "ai-coding-agent/proto"
	"ai-coding-agent/services/agent/internal/codeintel"
	"ai-coding-agent/services/agent/internal/db"
	"ai-coding-agent/services/agent/internal/llm"
	"ai-coding-agent/services/agent/internal/react"
	"ai-coding-agent/services/agent/internal/tools"
)

// getEnv returns the environment variable value or the fallback if unset/empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// placeholderLLM returns a fixed response until Eino integration is ready.
type placeholderLLM struct{}

func (p *placeholderLLM) Chat(ctx context.Context, messages []react.Message) (string, error) {
	return `{"thought": "I'm a placeholder LLM. Eino integration coming in the next phase.", "action": "finish", "summary": "Placeholder response"}`, nil
}

// reactLoop is the interface for the ReAct loop (JSON-prompt or native tool calling).
type reactLoop interface {
	Run(ctx context.Context, sessionID, userMsg string) ([]react.Event, error)
	OnStep(fn func(ctx context.Context, sessionID string, step react.StepData))
}

// agentServer implements the AgentService gRPC server.
type agentServer struct {
	pb.UnimplementedAgentServiceServer
	loop reactLoop
	db   *db.DB
}

func (s *agentServer) ProcessMessage(msg *pb.ChatMessage, stream grpc.ServerStreamingServer[pb.AgentEvent]) error {
	ctx := stream.Context()

	// Persist the incoming user message
	if s.db != nil {
		_ = s.db.SaveMessage(ctx, msg.SessionId, "user", msg.Content)
	}

	events, err := s.loop.Run(ctx, msg.SessionId, msg.Content)
	if err != nil {
		return status.Errorf(codes.Internal, "react loop error: %v", err)
	}

	// Persist the final assistant response (the "done" event summary)
	if s.db != nil {
		for _, ev := range events {
			if ev.Type == "done" {
				_ = s.db.SaveMessage(ctx, msg.SessionId, "assistant", ev.Content)
				break
			}
		}
	}

	for _, ev := range events {
		protoEvent := toProtoEvent(ev)
		if err := stream.Send(protoEvent); err != nil {
			return err
		}
	}
	return nil
}

func (s *agentServer) GetSteps(ctx context.Context, req *pb.GetStepsRequest) (*pb.GetStepsResponse, error) {
	if s.db == nil {
		return &pb.GetStepsResponse{
			Success: false,
			Error:   "database not connected",
		}, nil
	}

	steps, err := s.db.GetSteps(ctx, req.SessionId)
	if err != nil {
		return &pb.GetStepsResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to get steps: %v", err),
		}, nil
	}

	protoSteps := make([]*pb.AgentStepData, len(steps))
	for i, s := range steps {
		protoSteps[i] = &pb.AgentStepData{
			StepNumber:  int32(s.StepNumber),
			Thought:     s.Thought,
			Action:      s.Action,
			ActionInput: []byte(s.ActionInput),
			Observation: s.Observation,
			CreatedAt:   s.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return &pb.GetStepsResponse{
		Steps:   protoSteps,
		Success: true,
	}, nil
}

// toProtoEvent converts a react.Event into a proto.AgentEvent.
func toProtoEvent(ev react.Event) *pb.AgentEvent {
	switch ev.Type {
	case "thought":
		return &pb.AgentEvent{
			Event: &pb.AgentEvent_Thought{
				Thought: &pb.ThoughtEvent{Content: ev.Content},
			},
		}
	case "action":
		return &pb.AgentEvent{
			Event: &pb.AgentEvent_Action{
				Action: &pb.ActionEvent{Description: ev.Content},
			},
		}
	case "tool_output":
		return &pb.AgentEvent{
			Event: &pb.AgentEvent_ToolOutput{
				ToolOutput: &pb.ToolOutputEvent{Output: []byte(ev.Content)},
			},
		}
	case "done":
		return &pb.AgentEvent{
			Event: &pb.AgentEvent_Done{
				Done: &pb.DoneEvent{Summary: ev.Content},
			},
		}
	case "error":
		return &pb.AgentEvent{
			Event: &pb.AgentEvent_Error{
				Error: &pb.ErrorEvent{Message: ev.Content},
			},
		}
	default:
		return &pb.AgentEvent{
			Event: &pb.AgentEvent_Thought{
				Thought: &pb.ThoughtEvent{Content: ev.Content},
			},
		}
	}
}

// stepPersister creates an OnStep callback that saves steps to the database.
func stepPersister(database *db.DB) func(ctx context.Context, sessionID string, step react.StepData) {
	return func(ctx context.Context, sessionID string, step react.StepData) {
		actionInputJSON, _ := json.Marshal(step.ActionInput)
		if err := database.SaveAgentStep(ctx, sessionID, step.StepNumber, step.Thought, step.Action, json.RawMessage(actionInputJSON), step.Observation); err != nil {
			log.Printf("WARNING: failed to save agent step: %v", err)
		}
	}
}

func main() {
	// Load .env file (ignore error if not present)
	_ = godotenv.Load()

	// Connect to Tool Execution service
	toolAddr := os.Getenv("TOOL_SERVICE_ADDR")
	if toolAddr == "" {
		toolAddr = "localhost:8083"
	}

	toolClient, err := tools.NewGRPCToolClient(toolAddr)
	if err != nil {
		log.Printf("WARNING: could not connect to tool service at %s: %v", toolAddr, err)
		log.Println("Agent will start without tools (degraded mode)")
		toolClient = nil
	}
	if toolClient != nil {
		defer toolClient.Close()
	}

	// Connect to PostgreSQL
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://agent:agent123@localhost:5432/ai_coding_agent"
	}

	database, err := db.New(context.Background(), databaseURL)
	if err != nil {
		log.Printf("WARNING: could not connect to database: %v", err)
		log.Println("Agent will start without persistence (degraded mode)")
		database = nil
	}
	if database != nil {
		defer database.Close()
		log.Println("Connected to PostgreSQL")
	}

	// Set up tool registry and register remote tools
	registry := tools.NewRegistry()
	if toolClient != nil {
		toolClient.RegisterTools(registry)
	}

	// Connect to Code Intelligence service
	codeintelAddr := getEnv("CODEINTEL_SERVICE_ADDR", "localhost:8082")
	codeintelClient, err := codeintel.NewClient(codeintelAddr)
	if err != nil {
		log.Printf("WARNING: Failed to connect to Code Intel service: %v", err)
	} else {
		defer codeintelClient.Close()
		codeintelClient.RegisterTools(registry)
	}

	// Create Eino LLM client
	var loop reactLoop
	einoClient, err := llm.New(context.Background(),
		getEnv("LLM_PROVIDER", "openai"),
		getEnv("LLM_API_KEY", ""),
		getEnv("LLM_MODEL", ""),
	)
	if err != nil {
		log.Printf("WARNING: Failed to create Eino client: %v. Using placeholder with JSON-prompt loop.", err)
		// Fall back to JSON-prompt ReAct loop with placeholder LLM
		jsonLoop := react.NewReActLoop(&placeholderLLM{}, registry, 10)
		loop = jsonLoop
	} else {
		// Use native Eino tool calling
		nativeLoop := react.NewNativeReActLoop(einoClient.Model(), registry, 10)
		loop = nativeLoop
		log.Println("Using native Eino tool calling")
	}

	// Wire step persistence callback
	if database != nil {
		loop.OnStep(stepPersister(database))
	}

	// Start gRPC server
	lis, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterAgentServiceServer(s, &agentServer{loop: loop, db: database})

	log.Println("Agent service listening on :8081")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
