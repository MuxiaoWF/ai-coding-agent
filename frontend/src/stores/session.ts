"use client";
import { create } from "zustand";

export interface ChatEntry {
  id: string;
  role: "user" | "assistant";
  content: string;
  type: "message" | "thought" | "action" | "tool_output" | "done" | "error";
}

export interface ValidationItem {
  file?: string;
  line?: number;
  severity: string;
  message: string;
  rule?: string;
}

export interface ValidationResult {
  category: "tests" | "lint" | "types" | "security" | "review";
  passed: boolean;
  summary: string;
  items: ValidationItem[];
}

export interface AgentStep {
  stepNumber: number;
  thought: string;
  action: string;
  actionInput: Record<string, unknown>;
  observation: string;
  createdAt: string;
}

interface SessionState {
  // Chat state
  sessionId: string | null;
  messages: ChatEntry[];
  isAgentThinking: boolean;
  setSessionId: (id: string) => void;
  addMessage: (msg: ChatEntry) => void;
  setAgentThinking: (v: boolean) => void;
  clearMessages: () => void;

  // Validation state
  validationResults: ValidationResult[] | null;
  validationLoading: boolean;
  setValidationResults: (results: ValidationResult[]) => void;
  triggerValidation: (sessionId: string) => Promise<void>;

  // Timeline state
  agentSteps: AgentStep[];
  timelineLoading: boolean;
  setAgentSteps: (steps: AgentStep[]) => void;
  fetchAgentSteps: (sessionId: string) => Promise<void>;

  // Panel state
  bottomPanelTab: "validation" | "timeline";
  bottomPanelHeight: number;
  bottomPanelCollapsed: boolean;
  setBottomPanelTab: (tab: "validation" | "timeline") => void;
  setBottomPanelHeight: (h: number) => void;
  toggleBottomPanel: () => void;
}

export const useSessionStore = create<SessionState>((set, get) => ({
  // Chat state
  sessionId: null,
  messages: [],
  isAgentThinking: false,
  setSessionId: (id) => set({ sessionId: id }),
  addMessage: (msg) => set((state) => ({ messages: [...state.messages, msg] })),
  setAgentThinking: (v) => set({ isAgentThinking: v }),
  clearMessages: () => set({ messages: [] }),

  // Validation state
  validationResults: null,
  validationLoading: false,
  setValidationResults: (results) => set({ validationResults: results, validationLoading: false }),
  triggerValidation: async (sessionId: string) => {
    set({ validationLoading: true });
    try {
      const resp = await fetch(`http://localhost:8080/api/sessions/${sessionId}/validate`, {
        method: "POST",
      });
      if (!resp.ok) throw new Error("Validation request failed");
      const data = await resp.json();

      const results: ValidationResult[] = [];

      if (data.tests) {
        results.push({
          category: "tests",
          passed: data.tests.passed,
          summary: data.tests.passed
            ? `${data.tests.passed_count}/${data.tests.total} passed (${data.tests.duration_ms}ms)`
            : `${data.tests.failed_count}/${data.tests.total} failed`,
          items: [],
        });
      }

      if (data.lint && data.lint.length > 0) {
        results.push({
          category: "lint",
          passed: data.lint.length === 0,
          summary: `${data.lint.length} issue${data.lint.length !== 1 ? "s" : ""}`,
          items: data.lint.map((l: Record<string, unknown>) => ({
            file: l.file,
            line: l.line,
            severity: l.severity,
            message: l.message,
            rule: l.rule,
          })),
        });
      } else {
        results.push({
          category: "lint",
          passed: true,
          summary: "No issues",
          items: [],
        });
      }

      if (data.types) {
        results.push({
          category: "types",
          passed: data.types.passed,
          summary: data.types.passed ? "No errors" : `${data.types.errors?.length ?? 0} error(s)`,
          items: (data.types.errors ?? []).map((e: Record<string, unknown>) => ({
            file: e.file,
            line: e.line,
            severity: "error",
            message: e.message,
          })),
        });
      }

      if (data.security && data.security.length > 0) {
        results.push({
          category: "security",
          passed: false,
          summary: `${data.security.length} issue${data.security.length !== 1 ? "s" : ""}`,
          items: data.security.map((s: Record<string, unknown>) => ({
            file: s.file,
            line: s.line,
            severity: s.severity,
            message: s.description,
            rule: s.rule_id,
          })),
        });
      } else {
        results.push({
          category: "security",
          passed: true,
          summary: "No issues",
          items: [],
        });
      }

      if (data.review && data.review.length > 0) {
        results.push({
          category: "review",
          passed: false,
          summary: `${data.review.length} comment${data.review.length !== 1 ? "s" : ""}`,
          items: data.review.map((c: Record<string, unknown>) => ({
            file: c.file,
            line: c.line,
            severity: c.severity,
            message: c.comment,
          })),
        });
      } else {
        results.push({
          category: "review",
          passed: true,
          summary: "No issues",
          items: [],
        });
      }

      set({ validationResults: results, validationLoading: false });
    } catch (err) {
      console.error("Validation failed:", err);
      set({ validationLoading: false });
    }
  },

  // Timeline state
  agentSteps: [],
  timelineLoading: false,
  setAgentSteps: (steps) => set({ agentSteps: steps, timelineLoading: false }),
  fetchAgentSteps: async (sessionId: string) => {
    set({ timelineLoading: true });
    try {
      const resp = await fetch(`http://localhost:8080/api/sessions/${sessionId}/steps`);
      if (!resp.ok) throw new Error("Failed to fetch steps");
      const data = await resp.json();

      const steps: AgentStep[] = (data.steps ?? []).map((s: Record<string, unknown>) => ({
        stepNumber: s.step_number,
        thought: s.thought,
        action: s.action,
        actionInput: typeof s.action_input === "string" ? JSON.parse(s.action_input) : (s.action_input ?? {}),
        observation: s.observation,
        createdAt: s.created_at,
      }));

      set({ agentSteps: steps, timelineLoading: false });
    } catch (err) {
      console.error("Failed to fetch agent steps:", err);
      set({ timelineLoading: false });
    }
  },

  // Panel state
  bottomPanelTab: "validation",
  bottomPanelHeight: 250,
  bottomPanelCollapsed: false,
  setBottomPanelTab: (tab) => set({ bottomPanelTab: tab }),
  setBottomPanelHeight: (h) => set({ bottomPanelHeight: Math.max(200, Math.min(h, window.innerHeight * 0.5)) }),
  toggleBottomPanel: () => set((state) => ({ bottomPanelCollapsed: !state.bottomPanelCollapsed })),
}));
