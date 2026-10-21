"""openwebhands Python SDK.

A thin, dependency-free client that drives the ``openwebhands`` binary over the
Model Context Protocol (MCP) using stdio and JSON-RPC 2.0.
"""

from .client import BrowserClient, MCPError

__all__ = ["BrowserClient", "MCPError"]

__version__ = "0.1.0"
