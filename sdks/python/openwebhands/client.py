"""The client: one class, one daemon, no dependencies.

It is deliberately built on urllib rather than requests, and it shells out to
nothing except the daemon itself. `pip install openwebhands` pulls in no packages,
because a browser tool that needs a dependency tree to say hello is not easy to
integrate.
"""

from __future__ import annotations

import json
import os
import shutil
import secrets
import subprocess
import time
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Iterable, Optional

__version__ = "0.43.0"

DEFAULT_BASE_URL = "http://127.0.0.1:7373"
DEFAULT_SESSION = "default"

# How long the client waits for the daemon to answer after starting it. A cold
# Chrome takes a second or two on a laptop and rather longer on a loaded CI box.
_START_TIMEOUT_SECONDS = 20.0


class OpenWebHandsError(Exception):
    """The daemon answered, and the answer was an error."""

    def __init__(self, message: str, status: int = 0):
        super().__init__(message)
        self.message = message
        self.status = status

    def __str__(self) -> str:  # pragma: no cover - trivial
        return self.message


class NoMatchError(OpenWebHandsError):
    """Nothing on the page answered the instruction.

    This is the failure the deterministic matcher gives instead of guessing, so a
    caller can catch it, read the page, and try a different wording.
    """


class ConnectionFailed(OpenWebHandsError):
    """No daemon was reachable, and none could be started."""


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    # An HTTP daemon must never redirect a bearer token to another origin.
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class Browser:
    """A browser on this machine, driven over HTTP.

    Args:
        base_url: where the daemon listens.
        session: which session to use. Sessions are separate browsers; most code
            never names one and gets "default".
        start: when the daemon is not running and `openwebhands` is on PATH, start
            it. Set False to fail instead, which is what a long-running service
            usually wants.
        timeout: seconds to wait for one call.
        token: HTTP bearer token for an existing daemon; defaults to the environment.

    Use it as a context manager to close the session when the block ends.
    """

    def __init__(
        self,
        base_url: str = DEFAULT_BASE_URL,
        session: str = DEFAULT_SESSION,
        start: bool = True,
        timeout: float = 180.0,
        token: Optional[str] = None,
    ) -> None:
        self.base_url = base_url.rstrip("/")
        self.session = session
        self.timeout = timeout
        self._start = start
        self._token = os.environ.get("OPENWEBHANDS_HTTP_TOKEN", "") if token is None else token
        parsed = urllib.parse.urlparse(self.base_url)
        self._local = parsed.hostname in ("127.0.0.1", "localhost", "::1")
        if self._token and not self._local and parsed.scheme != "https":
            raise ValueError("HTTP bearer tokens require HTTPS for remote daemon URLs")
        if self._local:
            self._opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), _NoRedirect())
        else:
            self._opener = urllib.request.build_opener(_NoRedirect())
        self._started_process: Optional[subprocess.Popen] = None
        self._ready = False
        self._health: dict = {}

    # ---- lifecycle ---------------------------------------------------------

    def __enter__(self) -> "Browser":
        self.health()
        return self

    def __exit__(self, *_exc: object) -> None:
        self.close()

    def __repr__(self) -> str:
        return f"Browser(base_url={self.base_url!r}, session={self.session!r})"

    def health(self) -> dict:
        """Ask whether the daemon is up, starting it if asked to."""
        if self._ready:
            return self._health
        try:
            body = self._request("GET", "/health")
            self._ready = True
            self._health = body
            return body
        except ConnectionFailed:
            if not self._start:
                raise
            self._launch()
            self._health = self._request("GET", "/health")
            return self._health

    def _launch(self) -> None:
        """Start the daemon, once, if this client is allowed to.

        Only ever for the default local address: a client pointed at a remote
        daemon must never start a second one on the wrong machine.
        """
        parsed = urllib.parse.urlparse(self.base_url)
        if parsed.hostname not in ("127.0.0.1", "localhost") or parsed.scheme != "http":
            raise ConnectionFailed(
                f"no openwebhands daemon at {self.base_url}, and it is not a local "
                "address this client could start one on"
            )
        executable = shutil.which("openwebhands")
        if executable is None:
            raise ConnectionFailed(
                f"no openwebhands daemon at {self.base_url} and no `openwebhands` "
                "binary on PATH. Install the binary with the one-line installer "
                "(https://github.com/AMRITO-KUNDO/openwebhands#install) and it will "
                "be started for you, or run `openwebhands serve` yourself."
            )
        port = parsed.port or 7373
        if not self._token:
            self._token = secrets.token_hex(32)
        self._started_process = subprocess.Popen(
            [executable, "serve", "--addr", f"{parsed.hostname}:{port}"],
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            start_new_session=True,
            env={**os.environ, "OPENWEBHANDS_HTTP_TOKEN": self._token},
        )
        deadline = time.monotonic() + _START_TIMEOUT_SECONDS
        while time.monotonic() < deadline:
            try:
                self._request("GET", "/health")
                self._ready = True
                return
            except ConnectionFailed:
                if self._started_process.poll() is not None:
                    raise ConnectionFailed("openwebhands serve exited before becoming ready")
                time.sleep(0.15)
        raise ConnectionFailed(
            f"started `openwebhands serve` but it did not answer at {self.base_url} "
            f"within {_START_TIMEOUT_SECONDS:.0f}s"
        )

    def close(self) -> None:
        """Close this session's browser. The daemon keeps running."""
        try:
            self._request("POST", "/v1/close", {"session": self.session})
        except OpenWebHandsError:
            pass
        self._ready = False

    def shutdown(self) -> None:
        """Stop the daemon this client started, if it started one."""
        if self._started_process is not None:
            self._started_process.terminate()
            self._started_process = None
        self._ready = False

    # ---- navigation --------------------------------------------------------

    def goto(self, url: str, timeout_ms: Optional[int] = None) -> dict:
        """Navigate and return {url, title, status, status_text}."""
        payload: dict[str, Any] = {"session": self.session, "url": url}
        if timeout_ms is not None:
            payload["timeout_ms"] = timeout_ms
        return self._request("POST", "/v1/goto", payload)

    def evaluate(self, expression: str) -> Any:
        """Run one expression in the page and return what it produced."""
        return self._request(
            "POST", "/v1/evaluate", {"session": self.session, "expression": expression}
        )

    def text(self) -> str:
        """The page's visible text."""
        return self._request("GET", "/v1/text", session=True)["text"]

    # ---- reading -----------------------------------------------------------

    def snapshot(
        self,
        format: Optional[str] = None,
        full: bool = False,
        max_depth: Optional[int] = None,
        filter: Optional[str] = None,
        compact: bool = False,
    ) -> str:
        """The page as a tree, one line per node, each with a bracketed id.

        This is the text to read and to act on: the id on a line is what
        `click`, `fill` and the rest take.
        """
        return self.snapshot_details(
            format=format,
            full=full,
            max_depth=max_depth,
            filter=filter,
            compact=compact,
        )["tree"]

    def snapshot_details(
        self,
        format: Optional[str] = None,
        full: bool = False,
        max_depth: Optional[int] = None,
        filter: Optional[str] = None,
        compact: bool = False,
        with_ids: bool = False,
    ) -> dict:
        """The whole snapshot response: {url, title, tree, ids?}."""
        query: dict[str, Any] = {"session": self.session}
        if format:
            query["format"] = format
        if full:
            query["full"] = "true"
        if max_depth is not None:
            query["max_depth"] = max_depth
        if filter:
            query["filter"] = filter
        if compact:
            query["compact"] = "true"
        if with_ids:
            query["ids"] = "1"
        return self._request("GET", "/v1/snapshot", query=query)

    def extract(
        self,
        fields: Iterable[str],
        instruction: str = "",
    ) -> dict:
        """Pull the named fields off the page.

        The page answers what it answers: a field it does not show is omitted
        rather than invented, and a page that answers nothing raises
        NoMatchError.
        """
        return self._request(
            "POST",
            "/v1/extract",
            {"session": self.session, "fields": list(fields), "instruction": instruction},
        )["data"]

    # ---- acting ------------------------------------------------------------

    def act(self, instruction: str) -> dict:
        """Do what a sentence says: "fill the email with a@b.com".

        Needs no snapshot and no id. Fails with NoMatchError, naming what it could
        not find, rather than clicking something that merely scored highest.
        """
        return self._request(
            "POST", "/v1/run", {"session": self.session, "instruction": instruction}
        )

    def click(self, id: str) -> dict:
        return self._action("click", id)

    def fill(self, id: str, value: str) -> dict:
        return self._action("fill", id, value)

    def type(self, id: str, value: str) -> dict:
        return self._action("type", id, value)

    def press(self, id: str, key: str) -> dict:
        return self._action("press", id, key)

    def hover(self, id: str) -> dict:
        return self._action("hover", id)

    def check(self, id: str) -> dict:
        return self._action("check", id)

    def uncheck(self, id: str) -> dict:
        return self._action("uncheck", id)

    def scroll_to(self, id: str) -> dict:
        return self._action("scroll_to", id)

    def select(self, id: str, *values: str) -> dict:
        payload: dict[str, Any] = {"op": "select", "id": id}
        if len(values) == 1:
            payload["value"] = values[0]
        else:
            payload["values"] = list(values)
        return self._request("POST", "/v1/run", {"session": self.session, **payload})

    def run(self, actions: list[dict]) -> dict:
        """Run several actions in one call, in order."""
        return self._request(
            "POST", "/v1/run", {"session": self.session, "actions": actions}
        )

    def code(self, script: str) -> Any:
        """Run a script against a Playwright-shaped page. Off unless the daemon allows it."""
        return self._request(
            "POST", "/v1/run", {"session": self.session, "code": script}
        )

    def _action(self, op: str, id: str, value: Optional[str] = None) -> dict:
        payload: dict[str, Any] = {"session": self.session, "op": op, "id": id}
        if value is not None:
            payload["value"] = value
        return self._request("POST", "/v1/run", payload)

    # ---- capture -----------------------------------------------------------

    def screenshot(self, path: Optional[str] = None, full_page: bool = False) -> bytes:
        """A PNG of the page, written to path when one is given."""
        query: dict[str, Any] = {"session": self.session}
        if full_page:
            query["full_page"] = "true"
        image = self._request("GET", "/v1/screenshot", query=query, raw=True)
        if path:
            with open(path, "wb") as handle:
                handle.write(image)
        return image

    def pdf(self, path: Optional[str] = None, format: Optional[str] = None) -> bytes:
        """The page as a PDF, written to path when one is given."""
        query: dict[str, Any] = {"session": self.session}
        if format:
            query["format"] = format
        document = self._request("GET", "/v1/pdf", query=query, raw=True)
        if path:
            with open(path, "wb") as handle:
                handle.write(document)
        return document

    # ---- transport ---------------------------------------------------------

    def _request(
        self,
        method: str,
        path: str,
        payload: Optional[dict] = None,
        query: Optional[dict] = None,
        session: bool = False,
        raw: bool = False,
    ) -> Any:
        """One call. The only place urllib is mentioned."""
        if path not in ("/health", "/v1/close") and not self._ready and self._start:
            self.health()
        if session and query is None:
            query = {"session": self.session}
        url = self.base_url + path
        if query:
            url += "?" + urllib.parse.urlencode(query)

        data = None
        headers = {"Accept": "application/json"}
        if self._token:
            headers["Authorization"] = "Bearer " + self._token
        if payload is not None:
            data = json.dumps(payload).encode("utf-8")
            headers["Content-Type"] = "application/json"

        request = urllib.request.Request(url, data=data, headers=headers, method=method)
        try:
            with self._opener.open(request, timeout=self.timeout) as response:
                body = response.read()
                content_type = response.headers.get("Content-Type", "")
        except urllib.error.HTTPError as error:
            body = error.read()
            raise _error_from(body, error.code) from None
        except urllib.error.URLError as error:
            raise ConnectionFailed(
                f"no openwebhands daemon at {self.base_url} ({error.reason})"
            ) from None

        if raw or "application/json" not in content_type:
            return body
        if not body:
            return None
        return json.loads(body.decode("utf-8"))


# Client is the older, plainer name for the same thing. Both are exported so
# neither spelling has to be learned twice.
Client = Browser


def _error_from(body: bytes, status: int) -> OpenWebHandsError:
    """Turn an error body into the right exception, keeping the daemon's wording."""
    message = body.decode("utf-8", "replace").strip()
    try:
        decoded = json.loads(message)
        if isinstance(decoded, dict) and "error" in decoded:
            message = str(decoded["error"])
    except ValueError:
        pass
    if status == 422:
        return NoMatchError(message, status)
    return OpenWebHandsError(message, status)
