"use client";

import { AppNav } from "@/components/layout/app-nav";
import { Card, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { useCollectors } from "@/hooks/use-api";

export default function InvestigationsPage() {
  const { data } = useCollectors();
  const collectors: string[] = data?.collectors ?? [];

  return (
    <main className="min-h-screen p-6">
      <header className="mb-6 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Investigations</h1>
          <p className="text-slate-400 text-sm">Hunchly-style lifecycle management</p>
        </div>
        <AppNav />
      </header>
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {collectors.map((c) => (
          <Card key={c}>
            <CardTitle>{c}</CardTitle>
            <Badge className="mt-2">collector</Badge>
          </Card>
        ))}
      </div>
    </main>
  );
}
