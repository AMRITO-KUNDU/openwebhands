#!/usr/bin/env python3
"""Exercise a real MCP stdio handshake and wait for each response before EOF."""
import json
import queue
import subprocess
import sys
import threading
import time


def receive(proc, expected_id, timeout=10):
    if not hasattr(proc, "_line_queue"):
        proc._line_queue = queue.Queue()

        def _reader():
            for line in iter(proc.stdout.readline, ""):
                proc._line_queue.put(line)
            proc._line_queue.put(None)

        t = threading.Thread(target=_reader, daemon=True)
        t.start()

    deadline = time.monotonic() + timeout
    while True:
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            raise TimeoutError(f"timed out waiting for JSON-RPC id {expected_id}")
        try:
            line = proc._line_queue.get(timeout=remaining)
        except queue.Empty:
            raise TimeoutError(f"timed out waiting for JSON-RPC id {expected_id}")
        if not line:
            err = proc.stderr.read() if proc.stderr else ""
            raise RuntimeError(f"server closed stdout before response; stderr: {err.strip()}")
        try:
            message = json.loads(line)
        except json.JSONDecodeError:
            continue
        if message.get("id") == expected_id:
            if "error" in message:
                raise RuntimeError(f"JSON-RPC error for id {expected_id}: {message['error']}")
            return message.get("result")


def send(proc, message):
    proc.stdin.write(json.dumps(message) + "\n")
    proc.stdin.flush()


def main():
    binary = sys.argv[1] if len(sys.argv) > 1 else "./openwebhands"
    proc = subprocess.Popen(
        [binary], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
        stderr=subprocess.PIPE, text=True, bufsize=1,
    )
    try:
        send(proc, {
            "jsonrpc": "2.0", "id": 1, "method": "initialize",
            "params": {
                "protocolVersion": "2025-06-18", "capabilities": {},
                "clientInfo": {"name": "openwebhands-smoke", "version": "1"},
            },
        })
        init = receive(proc, 1)
        if not isinstance(init, dict) or not init.get("serverInfo"):
            raise RuntimeError(f"invalid initialize result: {init!r}")
        send(proc, {"jsonrpc": "2.0", "method": "notifications/initialized"})
        send(proc, {"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}})
        listed = receive(proc, 2)
        tools = listed.get("tools") if isinstance(listed, dict) else None
        if not isinstance(tools, list) or not tools:
            raise RuntimeError(f"tools/list returned no tools: {listed!r}")
        if any(tool.get("name") == "browser_captcha" for tool in tools if isinstance(tool, dict)):
            raise RuntimeError("tools/list unexpectedly exposes CAPTCHA solving")
        print(f"MCP initialize: {init['serverInfo'].get('name', 'server')} ready")
        print(f"MCP tools/list: received {len(tools)} tools")
    finally:
        if proc.stdin and not proc.stdin.closed:
            proc.stdin.close()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"MCP smoke failed: {exc}", file=sys.stderr)
        raise SystemExit(1)
