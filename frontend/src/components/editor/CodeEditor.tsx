"use client";
import { useEffect, useState } from "react";
import Editor from "@monaco-editor/react";

interface Props {
  filePath?: string;
  content?: string;
  onChange?: (value: string) => void;
}

function detectLanguage(filePath?: string): string {
  if (!filePath) return "typescript";
  const ext = filePath.split(".").pop()?.toLowerCase() ?? "";
  switch (ext) {
    case "go":
      return "go";
    case "py":
      return "python";
    case "ts":
    case "tsx":
      return "typescript";
    case "js":
    case "jsx":
      return "javascript";
    case "json":
      return "json";
    case "md":
      return "markdown";
    case "yaml":
    case "yml":
      return "yaml";
    case "css":
      return "css";
    case "html":
      return "html";
    case "sql":
      return "sql";
    case "sh":
    case "bash":
      return "shell";
    default:
      return "typescript";
  }
}

function getFileName(filePath?: string): string {
  if (!filePath) return "untitled";
  const parts = filePath.split("/");
  return parts[parts.length - 1] ?? filePath;
}

export function CodeEditor({ filePath, content, onChange }: Props) {
  const [code, setCode] = useState<string>(
    content ?? "// Open a file to start editing\n"
  );
  const language = detectLanguage(filePath);
  const fileName = getFileName(filePath);

  // Sync external content prop
  useEffect(() => {
    if (content !== undefined) {
      setCode(content);
    }
  }, [content]);

  const handleChange = (value: string | undefined) => {
    const newVal = value || "";
    setCode(newVal);
    onChange?.(newVal);
  };

  return (
    <div className="h-full flex flex-col">
      {/* Tab bar */}
      <div className="h-10 border-b border-gray-800 flex items-center px-4 bg-gray-900">
        <span className="text-sm text-gray-300">{fileName}</span>
        {filePath && (
          <span className="ml-2 text-xs text-gray-500 truncate">{filePath}</span>
        )}
      </div>
      {/* Editor */}
      <div className="flex-1">
        <Editor
          height="100%"
          language={language}
          value={code}
          onChange={handleChange}
          theme="vs-dark"
          options={{
            fontSize: 14,
            minimap: { enabled: false },
            scrollBeyondLastLine: false,
            wordWrap: "on",
            padding: { top: 16 },
          }}
        />
      </div>
    </div>
  );
}
