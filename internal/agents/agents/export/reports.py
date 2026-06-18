"""Investigation export — PDF/HTML/Parquet.

Spec: §4 Exports (PDF, Excel, HTML, JSON, Parquet)
"""

from __future__ import annotations

import json
from typing import Any


def export_html(investigation: dict[str, Any]) -> str:
    """Generate interactive HTML report."""
    data = json.dumps(investigation, indent=2)
    return f"""<!DOCTYPE html>
<html><head><title>ARES Report</title></head>
<body><h1>OSINT Dominion ARES Report</h1>
<pre>{data}</pre></body></html>"""


def export_parquet_rows(results: list[dict[str, Any]]) -> list[dict[str, Any]]:
    """Flatten results for Parquet export."""
    rows = []
    for r in results:
        for ent in r.get("entities", []):
            rows.append({"collector": r.get("collector"), **ent})
    return rows
