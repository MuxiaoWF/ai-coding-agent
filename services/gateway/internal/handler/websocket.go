package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// WSMessage — JSON message format for WebSocket
type WSMessage struct {
	Type      string `json:"type"`
	SessionID string `json:"session_id,omitempty"`
	Content   string `json:"content,omitempty"`
}

// AgentEvent — event from agent service
type AgentEvent struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

// AgentClient — interface for communicating with Agent service
type AgentClient interface {
	SendMessage(sessionID, content string, callback func(AgentEvent)) error
}

// WSHandler — manages WebSocket connections
type WSHandler struct {
	agentClient AgentClient
	sessions    map[string]*websocket.Conn
	mu          sync.RWMutex
}

// NewWSHandler creates a new WebSocket handler
func NewWSHandler(agent AgentClient) *WSHandler {
	return &WSHandler{
		agentClient: agent,
		sessions:    make(map[string]*websocket.Conn),
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// HandleWS handles WebSocket connections
func (h *WSHandler) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	var currentSessionID string

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				log.Printf("Client disconnected")
			} else {
				log.Printf("Read error: %v", err)
			}
			break
		}

		var msg WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			h.sendMessage(conn, WSMessage{
				Type:    "error",
				Content: "Invalid JSON message",
			})
			continue
		}

		switch msg.Type {
		case "session.create":
			sessionID := msg.SessionID
			if sessionID == "" {
				h.sendMessage(conn, WSMessage{
					Type:    "error",
					Content: "session_id is required",
				})
				continue
			}

			h.mu.Lock()
			h.sessions[sessionID] = conn
			h.mu.Unlock()

			currentSessionID = sessionID
			h.sendMessage(conn, WSMessage{
				Type:      "session.created",
				SessionID: sessionID,
			})

		case "chat.send":
			if currentSessionID == "" {
				h.sendMessage(conn, WSMessage{
					Type:    "error",
					Content: "No active session. Send session.create first.",
				})
				continue
			}

			if msg.Content == "" {
				h.sendMessage(conn, WSMessage{
					Type:    "error",
					Content: "content is required for chat.send",
				})
				continue
			}

			go func(sessionID, content string) {
				err := h.agentClient.SendMessage(sessionID, content, func(event AgentEvent) {
					h.sendMessage(conn, WSMessage{
						Type:      event.Type,
						SessionID: sessionID,
						Content:   event.Content,
					})
				})
				if err != nil {
					h.sendMessage(conn, WSMessage{
						Type:      "error",
						SessionID: sessionID,
						Content:   "Agent error: " + err.Error(),
					})
				}
			}(currentSessionID, msg.Content)

		default:
			h.sendMessage(conn, WSMessage{
				Type:    "error",
				Content: "Unknown message type: " + msg.Type,
			})
		}
	}

	// Clean up session on disconnect
	if currentSessionID != "" {
		h.mu.Lock()
		delete(h.sessions, currentSessionID)
		h.mu.Unlock()
		log.Printf("Session %s cleaned up", currentSessionID)
	}
}

func (h *WSHandler) sendMessage(conn *websocket.Conn, msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		log.Printf("Failed to send message: %v", err)
	}
}
