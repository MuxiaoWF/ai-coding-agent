package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "ai-coding-agent/proto"
	"ai-coding-agent/services/gateway/internal/handler"
	"ai-coding-agent/services/gateway/internal/router"
)

// stubAgentClient echoes messages back — used as fallback when Agent is unreachable.
type stubAgentClient struct{}

func (s *stubAgentClient) SendMessage(sessionID, content string, callback func(handler.AgentEvent)) error {
	callback(handler.AgentEvent{Type: "thought", Content: "Received: " + content})
	callback(handler.AgentEvent{Type: "done", Content: "Stub response — Agent service not connected."})
	return nil
}

// grpcAgentClient calls the Agent service via gRPC and streams events.
type grpcAgentClient struct {
	client pb.AgentServiceClient
}

func (g *grpcAgentClient) SendMessage(sessionID, content string, callback func(handler.AgentEvent)) error {
	stream, err := g.client.ProcessMessage(
		context.Background(),
		&pb.ChatMessage{
			SessionId: sessionID,
			Content:   content,
			Role:      "user",
		},
	)
	if err != nil {
		return fmt.Errorf("ProcessMessage RPC: %w", err)
	}

	for {
		protoEvent, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("stream recv: %w", err)
		}

		handlerEvent := toHandlerEvent(protoEvent)
		callback(handlerEvent)
	}
	return nil
}

// toHandlerEvent converts a proto.AgentEvent to a handler.AgentEvent.
func toHandlerEvent(ev *pb.AgentEvent) handler.AgentEvent {
	switch e := ev.Event.(type) {
	case *pb.AgentEvent_Thought:
		return handler.AgentEvent{Type: "thought", Content: e.Thought.Content}
	case *pb.AgentEvent_Action:
		desc := e.Action.Description
		if desc == "" {
			desc = e.Action.ToolName
		}
		return handler.AgentEvent{Type: "action", Content: desc}
	case *pb.AgentEvent_ToolOutput:
		return handler.AgentEvent{Type: "tool_output", Content: string(e.ToolOutput.Output)}
	case *pb.AgentEvent_Diff:
		return handler.AgentEvent{Type: "diff", Content: e.Diff.Diff}
	case *pb.AgentEvent_Done:
		return handler.AgentEvent{Type: "done", Content: e.Done.Summary}
	case *pb.AgentEvent_Error:
		return handler.AgentEvent{Type: "error", Content: e.Error.Message}
	default:
		return handler.AgentEvent{Type: "thought", Content: "unknown event"}
	}
}

func main() {
	// Load .env file (ignore error if not present)
	_ = godotenv.Load()

	// Connect to Agent service
	agentAddr := os.Getenv("AGENT_SERVICE_ADDR")
	if agentAddr == "" {
		agentAddr = "localhost:8081"
	}

	var agentClient handler.AgentClient

	conn, err := grpc.Dial(agentAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("WARNING: could not connect to agent service at %s: %v — using stub", agentAddr, err)
		agentClient = &stubAgentClient{}
	} else {
		log.Printf("Connected to agent service at %s", agentAddr)
		agentClient = &grpcAgentClient{client: pb.NewAgentServiceClient(conn)}
	}

	// Connect to Validation service
	validationAddr := os.Getenv("VALIDATION_SERVICE_ADDR")
	if validationAddr == "" {
		validationAddr = "localhost:8084"
	}

	var validationClient *handler.ValidationClient
	validationConn, err := grpc.Dial(validationAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("WARNING: could not connect to validation service at %s: %v — validation route disabled", validationAddr, err)
		validationClient = nil
	} else {
		log.Printf("Connected to validation service at %s", validationAddr)
		validationClient = handler.NewValidationClient(pb.NewValidationServiceClient(validationConn))
	}

	// Steps client — reuses the existing agent gRPC connection
	var stepsClient *handler.StepsClient
	if conn != nil {
		stepsClient = handler.NewStepsClient(pb.NewAgentServiceClient(conn))
	}

	// Connect to Tools service
	toolAddr := os.Getenv("TOOL_SERVICE_ADDR")
	if toolAddr == "" {
		toolAddr = "localhost:8083"
	}

	var toolsClient *handler.ToolsClient
	toolConn, err := grpc.Dial(toolAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("WARNING: could not connect to tools service at %s: %v — file routes disabled", toolAddr, err)
		toolsClient = nil
	} else {
		log.Printf("Connected to tools service at %s", toolAddr)
		toolsClient = handler.NewToolsClient(pb.NewToolServiceClient(toolConn))
	}

	wsHandler := handler.NewWSHandler(agentClient)
	r := router.New(wsHandler, validationClient, stepsClient, toolsClient)

	log.Printf("Gateway server starting on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
