"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

export default function Home() {
  const [projectPath, setProjectPath] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const router = useRouter();

  async function handleOpenProject() {
    if (!projectPath.trim()) return;
    setLoading(true);
    setError("");
    try {
      const res = await fetch("http://localhost:8080/api/sessions", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ project_path: projectPath }),
      });
      if (!res.ok) {
        throw new Error(`Failed to create session: ${res.statusText}`);
      }
      const data = await res.json();
      const params = new URLSearchParams({ path: projectPath });
      router.push(`/project/${data.session_id}?${params.toString()}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to open project");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center">
      <div className="w-full max-w-md rounded-lg border border-gray-700 bg-gray-900 p-8">
        <h1 className="mb-6 text-center text-2xl font-bold">
          AI Coding Agent
        </h1>
        <div className="space-y-4">
          <div>
            <label
              htmlFor="projectPath"
              className="mb-1 block text-sm text-gray-400"
            >
              Project Path
            </label>
            <input
              id="projectPath"
              type="text"
              value={projectPath}
              onChange={(e) => setProjectPath(e.target.value)}
              placeholder="/path/to/your/project"
              className="w-full rounded border border-gray-700 bg-gray-800 px-3 py-2 text-gray-100 placeholder-gray-500 focus:border-blue-500 focus:outline-none"
              onKeyDown={(e) => e.key === "Enter" && handleOpenProject()}
            />
          </div>
          {error && <p className="text-sm text-red-400">{error}</p>}
          <button
            onClick={handleOpenProject}
            disabled={loading || !projectPath.trim()}
            className="w-full rounded bg-blue-600 px-4 py-2 font-medium text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {loading ? "Opening..." : "Open Project"}
          </button>
        </div>
      </div>
    </div>
  );
}
