"use client";

import { useState } from "react";

interface Props {
  target: string;
}

/**
 * AI Co-Pilot chat — §4 natural language → full investigation
 */
export function CopilotChat({ target }: Props) {
  const [messages, setMessages] = useState<{ role: "user" | "assistant"; text: string }[]>([
    { role: "assistant", text: `Ready to investigate **${target}**. Ask me anything.` },
  ]);
  const [input, setInput] = useState("");

  async function send() {
    if (!input.trim()) return;
    const userMsg = input.trim();
    setInput("");
    setMessages((m) => [...m, { role: "user", text: userMsg }]);

    const api = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
    try {
      const res = await fetch(`${api}/api/v1/agents/query`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ query: `${userMsg} (target: ${target})` }),
      });
      const data = await res.json();
      setMessages((m) => [
        ...m,
        { role: "assistant", text: JSON.stringify(data, null, 2) },
      ]);
    } catch {
      setMessages((m) => [
        ...m,
        { role: "assistant", text: "API offline — start Go API and agent layer." },
      ]);
    }
  }

  return (
    <div className="flex flex-col h-[calc(100vh-8rem)]">
      <h2 className="text-sm font-semibold mb-3 text-slate-300">AI Co-Pilot</h2>
      <div className="flex-1 overflow-y-auto space-y-2 text-sm mb-3">
        {messages.map((msg, i) => (
          <div
            key={i}
            className={`rounded-lg px-3 py-2 ${
              msg.role === "user"
                ? "bg-sky-900/40 ml-4"
                : "bg-slate-800/80 mr-4"
            }`}
          >
            {msg.text}
          </div>
        ))}
      </div>
      <div className="flex gap-2">
        <input
          className="flex-1 rounded-md border border-[hsl(var(--border))] bg-[hsl(var(--card))] px-3 py-2 text-sm"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => e.key === "Enter" && send()}
          placeholder="Run recon on linked accounts..."
        />
        <button
          className="rounded-md bg-[hsl(var(--primary))] px-3 py-2 text-sm text-slate-950"
          onClick={send}
        >
          Send
        </button>
      </div>
    </div>
  );
}
