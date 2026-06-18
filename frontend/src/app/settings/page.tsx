"use client";

import { AppNav } from "@/components/layout/app-nav";
import { Card, CardTitle } from "@/components/ui/card";

export default function SettingsPage() {
  return (
    <main className="min-h-screen p-6">
      <header className="mb-6 flex justify-between">
        <h1 className="text-2xl font-semibold">Settings</h1>
        <AppNav />
      </header>
      <div className="grid gap-4 max-w-xl">
        <Card>
          <CardTitle>Compliance</CardTitle>
          <p className="text-sm text-slate-400 mt-2">Mode: strict · GDPR retention: 90 days</p>
        </Card>
        <Card>
          <CardTitle>Security</CardTitle>
          <p className="text-sm text-slate-400 mt-2">mTLS · PQC Kyber768 · Zero-Trust</p>
        </Card>
        <Card>
          <CardTitle>API Keys</CardTitle>
          <p className="text-sm text-slate-400 mt-2">Shodan · DeHashed · Wigle — configure in .env</p>
        </Card>
      </div>
    </main>
  );
}
