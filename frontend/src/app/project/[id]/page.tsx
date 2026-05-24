"use client";

import { useState, useCallback } from "react";
import { useParams, useSearchParams } from "next/navigation";
import { ChatPanel } from "@/components/chat/ChatPanel";
import { CodeEditor } from "@/components/editor/CodeEditor";
import { FileTree } from "@/components/sidebar/FileTree";
import { Terminal } from "@/components/terminal/Terminal";
import { BottomPanel } from "@/components/panel/BottomPanel";

export default function ProjectPage() {
  const params = useParams();
  const searchParams = useSearchParams();
  const sessionId = params.id as string;
  const projectPath = searchParams.get("path") ?? "";

  const [filePath, setFilePath] = useState<string | undefined>(undefined);
  const [fileContent, setFileContent] = useState<string | undefined>(undefined);

  const handleFileSelect = useCallback(
    async (path: string) => {
      setFilePath(path);
      setFileContent(undefined); // show loading state
      try {
        const res = await fetch(
          `/api/files/read/${encodeURIComponent(path)}`
        );
        if (!res.ok) {
          setFileContent(`// Failed to load file: ${res.statusText}`);
          return;
        }
        const data = await res.json();
        if (data.success) {
          setFileContent(data.content);
        } else {
          setFileContent(`// Error: ${data.error}`);
        }
      } catch {
        setFileContent("// Failed to fetch file content");
      }
    },
    []
  );

  return (
    <div className="flex h-screen flex-col">
      {/* Header toolbar */}
      <header className="flex h-12 shrink-0 items-center border-b border-gray-700 bg-gray-900 px-4">
        <span className="text-sm text-gray-400">
          Session: <span className="font-mono text-gray-200">{sessionId}</span>
        </span>
        {projectPath && (
          <span className="ml-4 text-xs text-gray-500 font-mono truncate">
            {projectPath}
          </span>
        )}
      </header>

      {/* Main content area */}
      <div className="flex flex-1 overflow-hidden">
        {/* Left sidebar - File Tree */}
        <aside className="w-64 shrink-0 border-r border-gray-700 overflow-y-auto">
          <FileTree
            projectPath={projectPath}
            onFileSelect={handleFileSelect}
          />
        </aside>

        {/* Center - Code Editor + Terminal + Bottom Panel */}
        <main className="flex-1 flex flex-col overflow-hidden">
          <div className="flex-1 overflow-hidden">
            <CodeEditor
              filePath={filePath}
              content={fileContent}
              onChange={(val) => setFileContent(val)}
            />
          </div>

          {/* Terminal panel */}
          <div className="h-48 shrink-0 border-t border-gray-700">
            <Terminal sessionId={sessionId} />
          </div>

          {/* Bottom panel - Validation + Timeline */}
          <BottomPanel sessionId={sessionId} />
        </main>

        {/* Right sidebar - Chat Panel */}
        <aside className="w-96 shrink-0 border-l border-gray-700">
          <ChatPanel sessionId={sessionId} />
        </aside>
      </div>
    </div>
  );
}
