"""Specialist agents — Recon, Verification, Deepfake, Crypto, Hypothesis.

Spec: §1 Agentic AI Layer specialist agents.
"""

from __future__ import annotations

from typing import Any

from langchain_core.messages import HumanMessage
from langchain_ollama import ChatOllama

from agents.state import InvestigationState
from agents.tools import CRYPTO_TOOLS, DEEPFAKE_TOOLS, HYPOTHESIS_TOOLS, RECON_TOOLS, VERIFY_TOOLS

# Local-first LLM per §3 (Ollama); swap for vLLM/OpenAI in production.
_llm = ChatOllama(model="llama3.1", temperature=0.1)


def _bind_tools(tools: list) -> Any:
    return _llm.bind_tools(tools)


def recon_agent(state: InvestigationState) -> dict:
    """Recon specialist — username, email, passive recon collectors."""
    llm = _bind_tools(RECON_TOOLS)
    prompt = f"Perform reconnaissance on target: {state['target']}. Use collectors."
    response = llm.invoke([HumanMessage(content=prompt)] + state.get("messages", []))
    findings = state.get("findings", []) + [{"agent": "recon", "summary": response.content}]
    return {"messages": [response], "findings": findings}


def verification_agent(state: InvestigationState) -> dict:
    """Verification specialist — source credibility, cross-checks."""
    llm = _bind_tools(VERIFY_TOOLS)
    prompt = "Verify findings and assign credibility scores."
    response = llm.invoke([HumanMessage(content=prompt)] + state.get("messages", []))
    return {"messages": [response], "verified": True}


def deepfake_agent(state: InvestigationState) -> dict:
    """Deepfake analyst — multimodal authenticity checks."""
    llm = _bind_tools(DEEPFAKE_TOOLS)
    response = llm.invoke([HumanMessage(content="Analyze media authenticity for investigation.")])
    return {"messages": [response]}


def crypto_agent(state: InvestigationState) -> dict:
    """Crypto tracer — on/off-chain correlation."""
    llm = _bind_tools(CRYPTO_TOOLS)
    response = llm.invoke([HumanMessage(content=f"Trace crypto exposure for {state['target']}")])
    return {"messages": [response]}


def hypothesis_agent(state: InvestigationState) -> dict:
    """Hypothesis generator — ACH-style competing hypotheses."""
    llm = _bind_tools(HYPOTHESIS_TOOLS)
    response = llm.invoke([HumanMessage(content="Generate competing hypotheses from findings.")])
    hypotheses = state.get("hypotheses", []) + [str(response.content)]
    return {"messages": [response], "hypotheses": hypotheses}
