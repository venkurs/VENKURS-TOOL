"""LangGraph supervisor — routes tasks to specialist agents.

Spec: §3 Agentic OSINT Core — autonomous planning, parallel execution, HITL.
"""

from __future__ import annotations

import argparse
import os

from dotenv import load_dotenv
from langchain_core.messages import HumanMessage
from langgraph.graph import END, START, StateGraph

from agents.specialists import (
    crypto_agent,
    deepfake_agent,
    hypothesis_agent,
    recon_agent,
    verification_agent,
)
from agents.state import InvestigationState

load_dotenv()


def supervisor_node(state: InvestigationState) -> dict:
    """Plan investigation steps (deterministic stub — LLM planner TODO)."""
    plan = [
        "recon",
        "verification",
        "deepfake",
        "crypto",
        "hypothesis",
    ]
    return {
        "plan": plan,
        "messages": [HumanMessage(content=f"Supervisor plan for {state['target']}: {plan}")],
    }


def route_next(state: InvestigationState) -> str:
    """Pop next step from plan or finish."""
    plan = list(state.get("plan") or [])
    if not plan:
        return "finish"
    return plan.pop(0)


def pop_plan(state: InvestigationState) -> dict:
    plan = list(state.get("plan") or [])
    if plan:
        plan = plan[1:]
    return {"plan": plan}


def report_node(state: InvestigationState) -> dict:
    findings = state.get("findings", [])
    hypotheses = state.get("hypotheses", [])
    report = (
        f"# Investigation Report: {state['target']}\n\n"
        f"Findings: {len(findings)}\n"
        f"Hypotheses: {len(hypotheses)}\n"
        f"Verified: {state.get('verified', False)}\n"
    )
    return {"report": report}


def build_graph() -> StateGraph:
    """Construct supervisor + specialist LangGraph."""
    graph = StateGraph(InvestigationState)

    graph.add_node("supervisor", supervisor_node)
    graph.add_node("recon", recon_agent)
    graph.add_node("verification", verification_agent)
    graph.add_node("deepfake", deepfake_agent)
    graph.add_node("crypto", crypto_agent)
    graph.add_node("hypothesis", hypothesis_agent)
    graph.add_node("advance", pop_plan)
    graph.add_node("report", report_node)

    graph.add_edge(START, "supervisor")
    graph.add_edge("supervisor", "recon")

    for agent in ("recon", "verification", "deepfake", "crypto", "hypothesis"):
        graph.add_edge(agent, "advance")

    graph.add_conditional_edges(
        "advance",
        route_next,
        {
            "recon": "recon",
            "verification": "verification",
            "deepfake": "deepfake",
            "crypto": "crypto",
            "hypothesis": "hypothesis",
            "finish": "report",
        },
    )
    graph.add_edge("report", END)

    return graph


def run_investigation(target: str) -> InvestigationState:
    app = build_graph().compile()
    initial: InvestigationState = {
        "messages": [],
        "target": target,
        "plan": [],
        "findings": [],
        "hypotheses": [],
        "verified": False,
        "report": "",
    }
    return app.invoke(initial)


def main() -> None:
    parser = argparse.ArgumentParser(description="ARES LangGraph Supervisor")
    parser.add_argument("--query", "--target", dest="target", required=True)
    args = parser.parse_args()

    if os.getenv("LANGCHAIN_TRACING_V2") == "true":
        print("LangSmith tracing enabled")

    result = run_investigation(args.target)
    print(result.get("report", "No report generated."))


if __name__ == "__main__":
    main()
