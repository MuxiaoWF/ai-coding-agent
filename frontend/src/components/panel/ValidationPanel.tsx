"use client";

import { useState } from "react";
import { useSessionStore, type ValidationResult } from "@/stores/session";

interface Props {
  sessionId: string;
}

const CATEGORY_LABELS: Record<string, string> = {
  tests: "Tests",
  lint: "Lint",
  types: "Type Check",
  security: "Security",
  review: "Code Review",
};

const SEVERITY_COLORS: Record<string, string> = {
  error: "text-red-400",
  warning: "text-yellow-400",
  info: "text-blue-400",
  high: "text-red-400",
  medium: "text-yellow-400",
  low: "text-blue-400",
};

export function ValidationPanel({ sessionId }: Props) {
  const results = useSessionStore((s) => s.validationResults);
  const loading = useSessionStore((s) => s.validationLoading);
  const [expanded, setExpanded] = useState<Set<string>>(new Set());

  const toggleCategory = (cat: string) => {
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(cat)) {
        next.delete(cat);
      } else {
        next.add(cat);
      }
      return next;
    });
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-full text-gray-500 text-sm">
        Running validation...
      </div>
    );
  }

  if (!results) {
    return (
      <div className="flex items-center justify-center h-full text-gray-500 text-sm">
        Validation results will appear here after the agent completes a task.
      </div>
    );
  }

  return (
    <div className="p-3 space-y-1">
      {results.map((r) => (
        <ValidationSection
          key={r.category}
          result={r}
          isExpanded={expanded.has(r.category)}
          onToggle={() => toggleCategory(r.category)}
        />
      ))}
    </div>
  );
}

function ValidationSection({
  result,
  isExpanded,
  onToggle,
}: {
  result: ValidationResult;
  isExpanded: boolean;
  onToggle: () => void;
}) {
  const icon = result.passed ? "✓" : "✗";
  const iconColor = result.passed ? "text-green-400" : "text-red-400";

  return (
    <div className="rounded bg-gray-800">
      <button
        className="flex items-center gap-2 w-full px-3 py-2 text-left text-sm hover:bg-gray-750"
        onClick={onToggle}
      >
        <span className={`font-bold ${iconColor}`}>{icon}</span>
        <span className="text-gray-200 font-medium">
          {CATEGORY_LABELS[result.category] ?? result.category}
        </span>
        <span className="text-gray-500 text-xs">({result.summary})</span>
      </button>

      {isExpanded && result.items.length > 0 && (
        <div className="px-3 pb-2 space-y-1">
          {result.items.map((item, i) => (
            <div
              key={i}
              className="flex items-start gap-2 text-xs pl-6 py-0.5"
            >
              <span className={SEVERITY_COLORS[item.severity] ?? "text-gray-400"}>
                {item.severity}
              </span>
              {item.file && (
                <span className="text-gray-400 font-mono">
                  {item.file}
                  {item.line ? `:${item.line}` : ""}
                </span>
              )}
              <span className="text-gray-300">{item.message}</span>
              {item.rule && (
                <span className="text-gray-600">({item.rule})</span>
              )}
            </div>
          ))}
        </div>
      )}

      {isExpanded && result.items.length === 0 && (
        <div className="px-3 pb-2 pl-6 text-xs text-gray-500">
          {result.passed ? "All checks passed." : "No details available."}
        </div>
      )}
    </div>
  );
}
