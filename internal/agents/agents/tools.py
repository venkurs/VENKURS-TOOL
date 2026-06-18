"""Agent tools — bridge to Go API, collectors, GraphRAG.

Spec: §3 Collectors, §2 GraphRAG integration.
"""

from __future__ import annotations

import os
from typing import Any

import httpx
from langchain_core.tools import tool


API_URL = os.getenv("GO_API_URL", "http://localhost:8080")


@tool
def run_collector(collector: str, target: str) -> dict[str, Any]:
    """Run an OSINT collector (username, email, phone, passive_recon, crypto, etc.)."""
  # TODO: POST /api/v1/collectors/{name}/run when backend is wired
    return {
        "collector": collector,
        "target": target,
        "status": "stub",
        "entities": [],
    }


@tool
def query_graph(entity_id: str, depth: int = 2) -> dict[str, Any]:
    """Retrieve GraphRAG neighborhood for an entity from Neo4j."""
    try:
        with httpx.Client(timeout=30.0) as client:
            r = client.get(f"{API_URL}/api/v1/entities/{entity_id}/graph")
            r.raise_for_status()
            return r.json()
    except Exception as e:
        return {"entity_id": entity_id, "error": str(e), "nodes": [], "edges": []}


@tool
def verify_source(url: str) -> dict[str, Any]:
    """CRAAP / source credibility check stub."""
    return {"url": url, "credibility_score": 0.5, "flags": []}


@tool
def trace_crypto(address: str, chain: str = "btc") -> dict[str, Any]:
    """Trace cryptocurrency address (cross-chain heuristics)."""
    return {
        "address": address,
        "chain": chain,
        "risk_score": 0.0,
        "related": [],
    }


@tool
def analyze_media(media_url: str) -> dict[str, Any]:
    """Deepfake / liveness analysis stub for images and video."""
    return {"media_url": media_url, "deepfake_score": 0.1, "liveness": "unknown"}


RECON_TOOLS = [run_collector, query_graph]
VERIFY_TOOLS = [verify_source, query_graph]
DEEPFAKE_TOOLS = [analyze_media]
CRYPTO_TOOLS = [trace_crypto, query_graph]
HYPOTHESIS_TOOLS = [query_graph, run_collector]

ALL_TOOLS = list(
    {t.name: t for t in RECON_TOOLS + VERIFY_TOOLS + DEEPFAKE_TOOLS + CRYPTO_TOOLS + HYPOTHESIS_TOOLS}.values()
)
