"""Shared state for LangGraph multi-agent investigations.

Spec: §3 Agentic OSINT Core — parallel execution, verification loops.
"""

from __future__ import annotations

from typing import Annotated, Any, TypedDict

from langgraph.graph.message import add_messages


class InvestigationState(TypedDict):
    """State passed between supervisor and specialist agents."""

    messages: Annotated[list, add_messages]
    target: str
    plan: list[str]
    findings: list[dict[str, Any]]
    hypotheses: list[str]
    verified: bool
    report: str
