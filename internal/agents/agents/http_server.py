"""HTTP server exposing LangGraph supervisor to Go API.

Spec: §3 Agentic OSINT Core, §4 API bridge
"""

from __future__ import annotations

import json
from http.server import BaseHTTPRequestHandler, HTTPServer

from agents.supervisor import run_investigation


class Handler(BaseHTTPRequestHandler):
    def _json(self, code: int, payload: dict) -> None:
        body = json.dumps(payload).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self) -> None:
        if self.path == "/health":
            self._json(200, {"status": "ok", "service": "ares-agents"})
        else:
            self._json(404, {"error": "not found"})

    def do_POST(self) -> None:
        if self.path != "/investigate":
            self._json(404, {"error": "not found"})
            return
        length = int(self.headers.get("Content-Length", 0))
        data = json.loads(self.rfile.read(length) or b"{}")
        target = data.get("target", "")
        if not target:
            self._json(400, {"error": "target required"})
            return
        result = run_investigation(target)
        self._json(200, {"target": target, "report": result.get("report", ""), "findings": result.get("findings", [])})

    def log_message(self, fmt: str, *args) -> None:
        pass


def main() -> None:
    port = 8090
    server = HTTPServer(("0.0.0.0", port), Handler)
    print(f"ARES agents HTTP server on :{port}")
    server.serve_forever()


if __name__ == "__main__":
    main()
