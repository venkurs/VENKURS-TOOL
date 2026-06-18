"use client";

import { AppNav } from "@/components/layout/app-nav";
import { Card, CardTitle } from "@/components/ui/card";

const events = [
  { ts: "2026-06-18T10:00:00Z", event: "Investigation created", actor: "analyst" },
  { ts: "2026-06-18T10:01:00Z", event: "Collector username completed", actor: "system" },
  { ts: "2026-06-18T10:02:00Z", event: "Graph node added", actor: "neo4j" },
];

export default function TimelinePage() {
  return (
    <main className="min-h-screen p-6">
      <header className="mb-6 flex justify-between">
        <h1 className="text-2xl font-semibold">Immersive Timeline</h1>
        <AppNav />
      </header>
      <div className="space-y-3 border-l border-slate-700 pl-4">
        {events.map((e, i) => (
          <Card key={i}>
            <CardTitle>{e.event}</CardTitle>
            <p className="text-xs text-slate-500 mt-1">{e.ts} · {e.actor}</p>
          </Card>
        ))}
      </div>
    </main>
  );
}
