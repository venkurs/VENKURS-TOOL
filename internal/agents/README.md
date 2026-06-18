# LangGraph agents

Python package for multi-step OSINT analysis.

## Install

From repository root:

```bash
python -m venv .venv
source .venv/bin/activate
pip install -e .
```

Requires Ollama (or compatible OpenAI API) for LLM calls. Set `OLLAMA_BASE_URL` and `OLLAMA_MODEL` in `.env`.

## Run

HTTP server (used by Go API):

```bash
PYTHONPATH=internal/agents python -m agents.http_server
# listens on :8090
```

CLI supervisor:

```bash
PYTHONPATH=internal/agents python -m agents.supervisor --target "user@example.com"
```

## Layout

- `supervisor.py` — graph orchestration
- `specialists.py` — recon, verification, deepfake, crypto, hypothesis
- `tools.py` — API/collector bridges
- `http_server.py` — REST bridge for Go

Optional extras: `pip install -e ".[bot,face,messenger]"`
