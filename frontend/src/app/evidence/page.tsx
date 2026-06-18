"use client";

import { AppNav } from "@/components/layout/app-nav";
import { Card, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";

export default function EvidencePage() {
  return (
    <main className="min-h-screen p-6">
      <header className="mb-6 flex justify-between">
        <h1 className="text-2xl font-semibold">Evidence Gallery</h1>
        <AppNav />
      </header>
      <p className="text-slate-400 text-sm mb-4">Immutable evidence chain · MinIO · PQC signatures</p>
      <div className="grid gap-4 md:grid-cols-3">
        {["screenshot.png", "report.json", "capture.pcap"].map((f) => (
          <Card key={f}>
            <CardTitle>{f}</CardTitle>
            <Badge className="mt-2">anchored</Badge>
          </Card>
        ))}
      </div>
    </main>
  );
}
