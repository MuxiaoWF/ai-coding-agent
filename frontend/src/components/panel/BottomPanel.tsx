"use client";

import { useRef, useCallback, useEffect } from "react";
import { useSessionStore } from "@/stores/session";
import { ValidationPanel } from "./ValidationPanel";
import { TimelinePanel } from "./TimelinePanel";

interface Props {
  sessionId: string;
}

export function BottomPanel({ sessionId }: Props) {
  const tab = useSessionStore((s) => s.bottomPanelTab);
  const height = useSessionStore((s) => s.bottomPanelHeight);
  const collapsed = useSessionStore((s) => s.bottomPanelCollapsed);
  const setTab = useSessionStore((s) => s.setBottomPanelTab);
  const setHeight = useSessionStore((s) => s.setBottomPanelHeight);
  const toggle = useSessionStore((s) => s.toggleBottomPanel);

  const panelRef = useRef<HTMLDivElement>(null);
  const dragRef = useRef<{ startY: number; startHeight: number } | null>(null);

  const handleMouseDown = useCallback(
    (e: React.MouseEvent) => {
      e.preventDefault();
      dragRef.current = { startY: e.clientY, startHeight: height };

      const handleMouseMove = (e: MouseEvent) => {
        if (!dragRef.current) return;
        const delta = dragRef.current.startY - e.clientY;
        setHeight(dragRef.current.startHeight + delta);
      };

      const handleMouseUp = () => {
        dragRef.current = null;
        document.removeEventListener("mousemove", handleMouseMove);
        document.removeEventListener("mouseup", handleMouseUp);
      };

      document.addEventListener("mousemove", handleMouseMove);
      document.addEventListener("mouseup", handleMouseUp);
    },
    [height, setHeight]
  );

  // Keyboard shortcut: Ctrl+J to toggle
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey && e.key === "j") {
        e.preventDefault();
        toggle();
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [toggle]);

  const effectiveHeight = collapsed ? 36 : height;

  return (
    <div
      ref={panelRef}
      className="shrink-0 border-t border-gray-700 bg-gray-900 flex flex-col"
      style={{ height: effectiveHeight }}
    >
      {/* Resize handle */}
      {!collapsed && (
        <div
          className="h-1 cursor-row-resize bg-gray-700 hover:bg-blue-500 transition-colors"
          onMouseDown={handleMouseDown}
        />
      )}

      {/* Tab bar */}
      <div className="flex items-center justify-between border-b border-gray-700 px-2 h-8 shrink-0">
        <div className="flex gap-1">
          <button
            className={`px-3 py-1 text-xs rounded-t ${
              tab === "validation"
                ? "bg-gray-800 text-gray-200"
                : "text-gray-500 hover:text-gray-300"
            }`}
            onClick={() => setTab("validation")}
          >
            Validation
          </button>
          <button
            className={`px-3 py-1 text-xs rounded-t ${
              tab === "timeline"
                ? "bg-gray-800 text-gray-200"
                : "text-gray-500 hover:text-gray-300"
            }`}
            onClick={() => setTab("timeline")}
          >
            Agent Timeline
          </button>
        </div>
        <button
          className="text-gray-500 hover:text-gray-300 text-xs"
          onClick={toggle}
          title="Toggle panel (Ctrl+J)"
        >
          {collapsed ? "▲" : "▼"}
        </button>
      </div>

      {/* Content */}
      {!collapsed && (
        <div className="flex-1 overflow-auto">
          {tab === "validation" ? (
            <ValidationPanel sessionId={sessionId} />
          ) : (
            <TimelinePanel sessionId={sessionId} />
          )}
        </div>
      )}
    </div>
  );
}
