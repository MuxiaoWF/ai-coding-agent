"use client";
import type { ChatEntry } from "@/stores/session";

const typeStyles: Record<ChatEntry["type"], string> = {
  message: "",
  thought: "border-l-2 border-yellow-500 bg-gray-800",
  action: "border-l-2 border-green-500 bg-gray-800",
  tool_output: "border-l-2 border-purple-500 bg-gray-800 font-mono text-sm",
  done: "border-l-2 border-green-400 bg-green-900/30",
  error: "border-l-2 border-red-400 bg-red-900/30",
};

const roleStyles: Record<ChatEntry["role"], string> = {
  user: "bg-blue-600",
  assistant: "bg-gray-700",
};

const typeLabels: Record<ChatEntry["type"], string> = {
  message: "",
  thought: "Thinking",
  action: "Action",
  tool_output: "Output",
  done: "Done",
  error: "Error",
};

export function ChatMessage({ entry }: { entry: ChatEntry }) {
  const isUser = entry.role === "user";
  const typeStyle = typeStyles[entry.type];
  const roleStyle = entry.type === "message" ? roleStyles[entry.role] : "";
  const label = entry.type === "message"
    ? isUser ? "You" : "Agent"
    : typeLabels[entry.type];

  return (
    <div className={`rounded-lg px-3 py-2 ${typeStyle} ${roleStyle}`}>
      {label && (
        <div className="mb-1 text-xs font-semibold uppercase tracking-wide text-gray-400">
          {label}
        </div>
      )}
      <div className="whitespace-pre-wrap text-sm text-gray-100">
        {entry.content}
      </div>
    </div>
  );
}
