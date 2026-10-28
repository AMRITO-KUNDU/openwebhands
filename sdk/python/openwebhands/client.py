"""Subprocess client for the openwebhands MCP server.

The client spawns the ``openwebhands`` binary and speaks MCP JSON-RPC 2.0 over
the process's stdin/stdout. It uses only the Python standard library.
"""

from __future__ import annotations

import json
import subprocess
import threading
from typing import Any, Optional

# Protocol version sent during the initialize handshake. The server negotiates
# its own version and returns it in the response.
PROTOCOL_VERSION = "2025-06-18"


class MCPError(RuntimeError):
    """Raised when the MCP server returns a JSON-RPC error."""


class BrowserClient:
    """Drive an ``openwebhands`` MCP server over stdio."""

    def __init__(self, binary_path: str = "./openwebhands", timeout: float = 30.0):
        self.binary_path = binary_path
        self.timeout = timeout
        self._proc: Optional[subprocess.Popen] = None
        self._next_id = 0
        self._lock = threading.Lock()

    # -- process lifecycle -------------------------------------------------
    def start(self) -> None:
        if self._proc is not None:
            return
        self._proc = subprocess.Popen(
            [self.binary_path],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            bufsize=1,
        )

    def close(self) -> None:
        if self._proc is None:
            return
        try:
            if self._proc.stdin:
                self._proc.stdin.close()
            self._proc.terminate()
            try:
                self._proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self._proc.kill()
        finally:
            self._proc = None

    def __enter__(self) -> "BrowserClient":
        self.start()
        return self

    def __exit__(self, *exc: Any) -> None:
        self.close()

    # -- JSON-RPC plumbing -------------------------------------------------
    def _request(self, method: str, params: Optional[dict] = None) -> Any:
        if self._proc is None:
            self.start()
        assert self._proc is not None and self._proc.stdin and self._proc.stdout

        with self._lock:
            self._next_id += 1
            req_id = self._next_id
            payload = {"jsonrpc": "2.0", "id": req_id, "method": method}
            if params is not None:
                payload["params"] = params

            self._proc.stdin.write(json.dumps(payload) + "\n")
            self._proc.stdin.flush()

            # Read until we see the response for this id (skip notifications).
            while True:
                line = self._proc.stdout.readline()
                if line == "":
                    stderr = ""
                    if self._proc.stderr:
                        stderr = self._proc.stderr.read()
                    raise MCPError(f"server closed the connection. stderr: {stderr.strip()}")
                line = line.strip()
                if not line:
                    continue
                try:
                    msg = json.loads(line)
                except json.JSONDecodeError:
                    continue  # not a JSON-RPC frame; ignore
                if msg.get("id") != req_id:
                    continue  # a notification or a different response
                if "error" in msg:
                    raise MCPError(str(msg["error"]))
                return msg.get("result")

    def _notify(self, method: str, params: Optional[dict] = None) -> None:
        if self._proc is None:
            self.start()
        assert self._proc is not None and self._proc.stdin
        payload = {"jsonrpc": "2.0", "method": method}
        if params is not None:
            payload["params"] = params
        with self._lock:
            self._proc.stdin.write(json.dumps(payload) + "\n")
            self._proc.stdin.flush()

    # -- MCP methods -------------------------------------------------------
    def initialize(self) -> Any:
        result = self._request(
            "initialize",
            {
                "protocolVersion": PROTOCOL_VERSION,
                "capabilities": {},
                "clientInfo": {"name": "openwebhands-python", "version": "0.1.0"},
            },
        )
        self._notify("notifications/initialized")
        return result

    def list_tools(self) -> Any:
        return self._request("tools/list", {})

    def call_tool(self, name: str, arguments: Optional[dict] = None) -> str:
        result = self._request(
            "tools/call", {"name": name, "arguments": arguments or {}}
        )
        return _extract_text(result)

    # -- convenience wrappers ---------------------------------------------
    def browser_look(self, mode: str = "compact", query: Optional[str] = None) -> str:
        arguments: dict[str, Any] = {"mode": mode}
        if query:
            arguments["query"] = query
        return self.call_tool("browser_look", arguments)

    def browser_map(self) -> str:
        """Compatibility alias for the current ``browser_look`` tool."""
        return self.browser_look()

    def browser_fill(
        self, handle: Optional[str] = None, value: str = "", *, target: Optional[str] = None
    ) -> str:
        if target is not None:
            arguments = {"target": target, "value": value}
        elif handle is not None:
            arguments = {"handle": handle, "value": value}
        else:
            raise ValueError("supply a visible target name or a handle")
        return self.call_tool("browser_fill", arguments)

    def browser_click(self, handle: Optional[str] = None, *, target: Optional[str] = None) -> str:
        if target is not None:
            arguments = {"target": target}
        elif handle is not None:
            arguments = {"handle": handle}
        else:
            raise ValueError("supply a visible target name or a handle")
        return self.call_tool("browser_click", arguments)

    def browser_navigate(self, url: str) -> str:
        return self.call_tool("browser_navigate", {"url": url})


def _extract_text(result: Any) -> str:
    """Flatten an MCP tools/call result into a plain string."""
    if result is None:
        return ""
    if isinstance(result, str):
        return result
    content = result.get("content") if isinstance(result, dict) else None
    if isinstance(content, list):
        parts = []
        for item in content:
            if isinstance(item, dict) and item.get("type") == "text":
                parts.append(item.get("text", ""))
        if parts:
            return "\n".join(parts)
    return json.dumps(result)
