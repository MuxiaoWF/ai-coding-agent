"use client";
import { useState, useEffect, useCallback } from "react";

interface FileNode {
  name: string;
  path: string;
  isDir: boolean;
  children?: FileNode[];
}

interface Props {
  projectPath: string;
  onFileSelect?: (path: string) => void;
}

function getFileIcon(name: string, isDir: boolean): string {
  if (isDir) return "\u{1F4C1}";
  const ext = name.split(".").pop()?.toLowerCase() ?? "";
  switch (ext) {
    case "go":
      return "\u{1F40D}";
    case "py":
      return "\u{1F40D}";
    case "ts":
    case "tsx":
      return "\u{1F4E6}";
    case "js":
    case "jsx":
      return "\u{1F4E6}";
    case "md":
      return "\u{1F4DD}";
    case "json":
      return "\u{1F4CB}";
    case "yaml":
    case "yml":
      return "\u{1F4CB}";
    default:
      return "\u{1F4C4}";
  }
}

async function fetchDirectory(path: string): Promise<FileNode[]> {
  const encoded = encodeURIComponent(path);
  const res = await fetch(`/api/files/list/${encoded}`);
  if (!res.ok) return [];
  const data = await res.json();
  if (!data.success) return [];
  return (data.entries ?? []).map((e: { name: string; path: string; isDir: boolean }) => ({
    name: e.name,
    path: e.path,
    isDir: e.isDir,
  }));
}

function TreeNode({
  node,
  depth,
  onFileSelect,
}: {
  node: FileNode;
  depth: number;
  onFileSelect?: (path: string) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const [children, setChildren] = useState<FileNode[]>([]);
  const [loaded, setLoaded] = useState(false);

  const handleClick = useCallback(async () => {
    if (node.isDir) {
      const next = !expanded;
      setExpanded(next);
      if (next && !loaded) {
        const entries = await fetchDirectory(node.path);
        setChildren(entries);
        setLoaded(true);
      }
    } else {
      onFileSelect?.(node.path);
    }
  }, [expanded, loaded, node, onFileSelect]);

  return (
    <div>
      <button
        onClick={handleClick}
        className="w-full text-left px-2 py-1 text-sm hover:bg-gray-800 flex items-center"
        style={{ paddingLeft: `${depth * 16 + 8}px` }}
      >
        {node.isDir ? (
          <span className="mr-1 text-gray-500">{expanded ? "▾" : "▸"}</span>
        ) : (
          <span className="mr-1 text-xs">{getFileIcon(node.name, false)}</span>
        )}
        {node.isDir && (
          <span className="mr-1 text-xs">{getFileIcon(node.name, true)}</span>
        )}
        <span className={node.isDir ? "text-blue-400" : "text-gray-300"}>
          {node.name}
        </span>
      </button>
      {node.isDir &&
        expanded &&
        children.map((child) => (
          <TreeNode
            key={child.path}
            node={child}
            depth={depth + 1}
            onFileSelect={onFileSelect}
          />
        ))}
    </div>
  );
}

export function FileTree({ projectPath, onFileSelect }: Props) {
  const [rootEntries, setRootEntries] = useState<FileNode[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!projectPath) return;
    setLoading(true);
    fetchDirectory(projectPath).then((entries) => {
      setRootEntries(entries);
      setLoading(false);
    });
  }, [projectPath]);

  return (
    <div className="py-2">
      <div className="px-4 py-2 text-xs font-medium text-gray-500 uppercase tracking-wider">
        Explorer
      </div>
      {loading && (
        <div className="px-4 py-2 text-xs text-gray-500">Loading...</div>
      )}
      {!loading && rootEntries.length === 0 && (
        <div className="px-4 py-2 text-xs text-gray-500">No files found</div>
      )}
      {rootEntries.map((node) => (
        <TreeNode
          key={node.path}
          node={node}
          depth={0}
          onFileSelect={onFileSelect}
        />
      ))}
    </div>
  );
}
