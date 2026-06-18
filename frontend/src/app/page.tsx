"use client";

import { InvestigationGraph } from "@/components/graph/investigation-graph";
import { CopilotChat } from "@/components/chat/copilot-chat";
import { AppNav } from "@/components/layout/app-nav";
import { useEntityGraph } from "@/hooks/use-api";
import { useState } from "react";

/**
 * Main dashboard — §4 Web Dashboard
 * Cytoscape graph + AI co-pilot + investigation controls
 */
export default function DashboardPage() {
  const [target, setTarget] = useState("example@domain.com");
  const { data: graph } = useEntityGraph(target);

  return (
    <main className="min-h-screen grid grid-rows-[auto_1fr]">
      <header className="border-b border-[hsl(var(--border))] px-6 py-4 flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">OSINT Dominion ARES</h1>
          <p className="text-sm text-slate-400">Absolute Recon & Evidence System</p>
        </div>
        <AppNav />
        <div className="flex gap-2">
          <input
            className="rounded-md border border-[hsl(var(--border))] bg-[hsl(var(--card))] px-3 py-2 text-sm w-72"
            value={target}
            onChange={(e) => setTarget(e.target.value)}
            placeholder="Investigation target"
          />
          <button
            className="rounded-md bg-[hsl(var(--primary))] px-4 py-2 text-sm font-medium text-slate-950"
            onClick={() => fetch(`/api/investigate`, {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({ target }),
            })}
          >
            Investigate
          </button>
        </div>
      </header>

      <div className="grid grid-cols-1 lg:grid-cols-[1fr_380px] gap-0 min-h-0">
        <section className="p-4 min-h-[60vh]">
          <InvestigationGraph target={target} graphData={graph} />
        </section>
        <aside className="border-l border-[hsl(var(--border))] p-4">
          <CopilotChat target={target} />
        </aside>
      </div>
    </main>
  );
}
