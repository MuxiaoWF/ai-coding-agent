"use client";
import { useEffect, useRef } from "react";
import { useWebSocket, WSMessage } from "@/hooks/useWebSocket";
import { useSessionStore } from "@/stores/session";
import { ChatMessage } from "./ChatMessage";
import { ChatInput } from "./ChatInput";

interface Props {
  sessionId: string;
}

export function ChatPanel({ sessionId }: Props) {
  const { connected, send, onMessage } = useWebSocket("ws://localhost:8080/ws");
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const messages = useSessionStore((s) => s.messages);
  const isAgentThinking = useSessionStore((s) => s.isAgentThinking);
  const addMessage = useSessionStore((s) => s.addMessage);
  const setAgentThinking = useSessionStore((s) => s.setAgentThinking);
  const triggerValidation = useSessionStore((s) => s.triggerValidation);

  // On connect: send session.create
  useEffect(() => {
    if (connected) {
      send({ type: "session.create", session_id: sessionId });
    }
  }, [connected, sessionId, send]);

  // Listen for agent events
  useEffect(() => {
    const unsub = onMessage((msg: WSMessage) => {
      switch (msg.type) {
        case "thought":
          addMessage({
            id: crypto.randomUUID(),
            role: "assistant",
            content: msg.content ?? "",
            type: "thought",
          });
          break;
        case "action":
          addMessage({
            id: crypto.randomUUID(),
            role: "assistant",
            content: msg.content ?? "",
            type: "action",
          });
          break;
        case "tool_output":
          addMessage({
            id: crypto.randomUUID(),
            role: "assistant",
            content: msg.content ?? "",
            type: "tool_output",
          });
          break;
        case "done":
          addMessage({
            id: crypto.randomUUID(),
            role: "assistant",
            content: msg.content ?? "Task complete",
            type: "done",
          });
          setAgentThinking(false);
          triggerValidation(sessionId);
          break;
        case "error":
          addMessage({
            id: crypto.randomUUID(),
            role: "assistant",
            content: msg.content ?? "An error occurred",
            type: "error",
          });
          setAgentThinking(false);
          break;
      }
    });
    return unsub;
  }, [onMessage, addMessage, setAgentThinking, triggerValidation, sessionId]);

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const handleSend = (text: string) => {
    addMessage({
      id: crypto.randomUUID(),
      role: "user",
      content: text,
      type: "message",
    });
    setAgentThinking(true);
    send({ type: "chat.send", content: text, session_id: sessionId });
  };

  return (
    <div className="flex h-full flex-col bg-gray-900">
      {/* Header */}
      <div className="flex items-center justify-between border-b border-gray-700 px-4 py-2">
        <h2 className="text-sm font-semibold text-gray-300">Agent Chat</h2>
        <div className="flex items-center gap-2">
          {isAgentThinking && (
            <span className="text-xs text-yellow-400 animate-pulse">
              thinking...
            </span>
          )}
          <span
            className={`h-2 w-2 rounded-full ${connected ? "bg-green-500" : "bg-red-500"}`}
            title={connected ? "Connected" : "Disconnected"}
          />
        </div>
      </div>

      {/* Messages */}
      <div className="flex-1 overflow-y-auto p-4 space-y-2">
        {messages.map((msg) => (
          <ChatMessage key={msg.id} entry={msg} />
        ))}
        <div ref={messagesEndRef} />
      </div>

      {/* Input */}
      <ChatInput
        onSend={handleSend}
        disabled={!connected || isAgentThinking}
      />
    </div>
  );
}
