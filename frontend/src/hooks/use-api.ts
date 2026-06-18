"use client";

import { useQuery } from "@tanstack/react-query";

const API = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export function useInvestigations() {
  return useQuery({
    queryKey: ["investigations"],
    queryFn: async () => {
      const r = await fetch(`${API}/api/v1/status`);
      return r.json();
    },
  });
}

export function useCollectors() {
  return useQuery({
    queryKey: ["collectors"],
    queryFn: async () => {
      const r = await fetch(`${API}/api/v1/collectors`);
      return r.json();
    },
  });
}

export function useEntityGraph(entityId: string) {
  return useQuery({
    queryKey: ["graph", entityId],
    queryFn: async () => {
      const r = await fetch(`${API}/api/v1/entities/${entityId}/graph`);
      return r.json();
    },
    enabled: !!entityId,
  });
}
