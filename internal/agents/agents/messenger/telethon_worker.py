"""Messenger dump module — Telethon/Pyrogram.

Spec: §3 Messenger parser
"""

from __future__ import annotations

from typing import Any


async def dump_channel(target: str, session: str = "") -> dict[str, Any]:
    """Dump messenger data (stub — wire Telethon)."""
    return {
        "target": target,
        "session": session or "default",
        "messages": [],
        "format": "parquet",
        "status": "stub",
    }
