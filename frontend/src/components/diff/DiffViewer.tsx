"use client";
import { DiffEditor } from "@monaco-editor/react";

interface Props {
  original: string;
  modified: string;
  language?: string;
}

export function DiffViewer({
  original,
  modified,
  language = "typescript",
}: Props) {
  return (
    <div className="h-full">
      <DiffEditor
        height="100%"
        language={language}
        original={original}
        modified={modified}
        theme="vs-dark"
        options={{
          readOnly: true,
          renderSideBySide: true,
          fontSize: 14,
        }}
      />
    </div>
  );
}
