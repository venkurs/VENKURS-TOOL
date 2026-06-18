"use client";

import { AppNav } from "@/components/layout/app-nav";
import { Card, CardTitle } from "@/components/ui/card";

export default function GeointPage() {
  return (
    <main className="min-h-screen p-6">
      <header className="mb-6 flex justify-between">
        <h1 className="text-2xl font-semibold">GEOINT — Kepler.gl</h1>
        <AppNav />
      </header>
      <Card className="min-h-[400px] flex items-center justify-center text-slate-500">
        <div className="text-center">
          <CardTitle>Map Layer</CardTitle>
          <p className="text-sm mt-2">Wigle · EXIF · ADSB · MarineTraffic · Sentinel Hub</p>
          <p className="text-xs mt-4">Integrate Kepler.gl + map tiles</p>
        </div>
      </Card>
    </main>
  );
}
