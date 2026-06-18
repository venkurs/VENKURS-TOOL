"use client";

import { AppNav } from "@/components/layout/app-nav";
import { InvestigationGraph } from "@/components/graph/investigation-graph";
import { useState } from "react";

export default function EntitiesPage() {
  const [id, setId] = useState("target");
  return (
    <main className="min-h-screen p-6">
      <header className="mb-6 flex justify-between">
        <h1 className="text-2xl font-semibold">Entities & Graph</h1>
        <AppNav />
      </header>
      <input
        className="mb-4 rounded border border-slate-700 bg-slate-900 px-3 py-2 text-sm"
        value={id}
        onChange={(e) => setId(e.target.value)}
      />
      <InvestigationGraph target={id} />
    </main>
  );
}
