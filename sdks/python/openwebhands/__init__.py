"""openwebhands — a browser for agents, from Python.

    import openwebhands

    browser = openwebhands.Browser()      # starts the daemon if it is not running
    browser.goto("https://example.com")
    print(browser.snapshot())
    browser.act("click the more information link")

No model, no API key, no account: this is a client for a browser that is already
on your machine. The daemon it talks to is one binary — `openwebhands serve` —
and this package starts it for you when it is on PATH.
"""

from .client import (
    Browser,
    Client,
    ConnectionFailed,
    NoMatchError,
    OpenWebHandsError,
    DEFAULT_BASE_URL,
    DEFAULT_SESSION,
    __version__,
)

__all__ = [
    "Browser",
    "Client",
    "OpenWebHandsError",
    "NoMatchError",
    "ConnectionFailed",
    "DEFAULT_BASE_URL",
    "DEFAULT_SESSION",
    "__version__",
]
