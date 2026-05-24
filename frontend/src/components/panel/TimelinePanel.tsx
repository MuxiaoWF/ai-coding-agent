"use client";

import { useState, useEffect } from "react";
import { useSessionStore, type AgentStep } from "@/stores/session";

interface Props {
  sessionId: string;
}

export function TimelinePanel({ sessionId }: Props) {
  const steps = useSessionStore((s) => s.agentSteps);
  const loading = useSessionStore((s) => s.timelineLoading);
  const fetchSteps = useSessionStore((s) => s.fetchAgentSteps);
  const [expanded, setExpanded] = useState<Set<number>>(new Set());

  // Fetch steps on first open
  useEffect(() => {
    if (steps.length === 0 && !loading) {
      fetchSteps(sessionId);
    }
  }, [sessionId, steps.length, loading, fetchSteps]);

  const toggleStep = (stepNum: number) => {
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(stepNum)) {
        next.delete(stepNum);
      } else {
        next.add(stepNum);
      }
      return next;
    });
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-full text-gray-500 text-sm">
        Loading timeline...
      </div>
    );
  }

  if (steps.length === 0) {
    return (
      <div className="flex items-center justify-center h-full text-gray-500 text-sm">
        Agent steps will appear here after the agent processes a message.
      </div>
    );
  }

  return (
    <div className="p-3">
      <div className="relative">
        {/* Timeline line */}
        <div className="absolute left-3 top-0 bottom-0 w-px bg-gray-700" />

        {steps.map((step) => (
          <TimelineNode
            key={step.stepNumber}
            step={step}
            isExpanded={expanded.has(step.stepNumber)}
            onToggle={() => toggleStep(step.stepNumber)}
          />
        ))}
      </div>
    </div>
  );
}

function TimelineNode({
  step,
  isExpanded,
  onToggle,
}: {
  step: AgentStep;
  isExpanded: boolean;
  onToggle: () => void;
}) {
  const isThinking = step.action === "" || step.action === "finish";
  const dotColor = isThinking ? "bg-yellow-500" : "bg-green-500";
  const label = isThinking ? "Thinking" : step.action;

  return (
    <div className="relative pl-8 pb-3">
      {/* Dot */}
      <div
        className={`absolute left-1.5 top-1 w-3 h-3 rounded-full ${dotColor} border-2 border-gray-900 z-10`}
      />

      {/* Header */}
      <button
        className="flex items-center gap-2 text-left text-sm hover:bg-gray-800 rounded px-2 py-1 -ml-2"
        onClick={onToggle}
      >
        <span className="text-gray-500 text-xs font-mono">
          #{step.stepNumber}
        </span>
        <span className="text-gray-200 font-medium">{label}</span>
        {step.thought && (
          <span className="text-gray-500 text-xs truncate max-w-md">
            {step.thought.slice(0, 80)}
            {step.thought.length > 80 ? "..." : ""}
          </span>
        )}
      </button>

      {/* Expanded details */}
      {isExpanded && (
        <div className="mt-1 ml-2 space-y-2">
          {step.thought && (
            <div className="rounded bg-gray-800 p-2">
              <div className="text-xs text-gray-500 mb-1">Thought</div>
              <div className="text-xs text-gray-300 whitespace-pre-wrap">
                {step.thought}
              </div>
            </div>
          )}

          {Object.keys(step.actionInput).length > 0 && (
            <div className="rounded bg-gray-800 p-2">
              <div className="text-xs text-gray-500 mb-1">Input</div>
              <pre className="text-xs text-gray-300 overflow-auto max-h-32">
                {JSON.stringify(step.actionInput, null, 2)}
              </pre>
            </div>
          )}

          {step.observation && (
            <div className="rounded bg-gray-800 p-2">
              <div className="text-xs text-gray-500 mb-1">Output</div>
              <pre className="text-xs text-gray-300 whitespace-pre-wrap overflow-auto max-h-32">
                {step.observation}
              </pre>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
