"use client";
import { useEffect, useRef } from "react";
import { Terminal as XTerminal } from "xterm";
import { FitAddon } from "xterm-addon-fit";
import "xterm/css/xterm.css";

interface Props {
  sessionId: string;
}

export function Terminal({ sessionId }: Props) {
  const termRef = useRef<HTMLDivElement>(null);
  const terminalRef = useRef<XTerminal | null>(null);

  useEffect(() => {
    if (!termRef.current) return;

    const terminal = new XTerminal({
      theme: {
        background: "#1e1e1e",
        foreground: "#cccccc",
        cursor: "#ffffff",
      },
      fontSize: 14,
      fontFamily: "monospace",
    });

    const fitAddon = new FitAddon();
    terminal.loadAddon(fitAddon);
    terminal.open(termRef.current);

    // 等容器尺寸就绪后再 fit（多次尝试确保生效）
    const tryFit = () => {
      try {
        fitAddon.fit();
      } catch {
        // ignore
      }
    };
    requestAnimationFrame(tryFit);
    setTimeout(tryFit, 100);

    terminalRef.current = terminal;

    // Write welcome message
    terminal.writeln("AI Coding Agent Terminal");
    terminal.writeln("Type commands to execute in the sandbox.");
    terminal.writeln("");

    // Handle user input - for now just echo
    // Real terminal I/O will be wired via WebSocket in Phase 3
    terminal.onData((data) => {
      if (data === "\r") {
        terminal.writeln("");
        terminal.write("$ ");
      } else {
        terminal.write(data);
      }
    });

    terminal.write("$ ");

    // Handle resize
    const resizeObserver = new ResizeObserver(() => {
      try {
        fitAddon.fit();
      } catch {
        // ignore
      }
    });
    resizeObserver.observe(termRef.current);

    return () => {
      resizeObserver.disconnect();
      terminal.dispose();
    };
  }, [sessionId]);

  return <div ref={termRef} className="h-full w-full" />;
}
