# Live runbook

> **Automated:** `python3 scripts/live-test.py` does everything below and
> reports PASS/FAIL per check. It needs a `chromium` on PATH and a built
> binary, and no network access. Use it first; use the manual steps when you
> need to see a specific thing for yourself.


Paste everything below into your coding agent (Claude Code, Codex, Cursor). It
sets the project up, starts a browser and the daemon, runs a deterministic live
flow, and reports a result. The agent should not claim success for a step it did
not see succeed.

---

## Task: get `openwebhands` running end-to-end on this machine and report results

You are working with `openwebhands`, a Go framework that gives AI agents a
browser over MCP and a CLI. Get it running against a real browser and report what
you observe. Change application code only if a step fails; if you do, note it.

### 1. Check prerequisites

```bash
go version        # need Go 1.25.5 or newer
git --version
```

Find a Chromium browser and note which one:

```bash
for b in google-chrome google-chrome-stable chromium chromium-browser brave-browser; do command -v "$b" && break; done
```

### 2. Get the code and build

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build -o openwebhands ./apps/cli
./openwebhands --version        # expect: openwebhands <version>
```

This runbook assumes you already have an authorized checkout. The repository is not
currently available as an anonymous public clone; cloning requires GitHub access. You
can also build from a source archive supplied by the maintainer.

### 3. Start a browser with CDP

Use whichever Chrome you found:

```bash
google-chrome --headless=new --remote-debugging-port=9222 \
  --no-first-run --user-data-dir=/tmp/ab-chrome about:blank &
sleep 2
curl -s http://127.0.0.1:9222/json/version   # must return JSON, not empty
```

If that JSON is empty, the browser did not start — fix this before continuing.

### 4. Start the daemon

```bash
./openwebhands serve &
sleep 1
./openwebhands ping            # expect: pong
```

### 5. Live smoke test against a real site

```bash
./openwebhands open https://example.com
./openwebhands snapshot
./openwebhands map
./openwebhands read --max-chars 300
./openwebhands assert "document.title.length > 0"     # expect: PASS
```

### 6. Deterministic local flow (no network)

```bash
( cd fixtures && python3 -m http.server 8000 & )
sleep 1
./openwebhands run recipes/local-login.json            # expect: PASS 6/6
```

If refs differ from the note in the recipe, run `./openwebhands map` first, note
the actual refs for the username field, password field and button, and report
them (do not silently edit the recipe).

### 7. Benchmark

```bash
./openwebhands bench recipes/
```

Report the `score: N/M recipes passed` line.

### 8. Observability check

```bash
curl -s http://127.0.0.1:9090/metrics | head -20
```

### 9. Report back, in exactly this shape

- OS + `go version` + which browser binary you used
- Step 3: the CDP JSON (or "failed to start")
- Step 4: `ping` output
- Step 5: the exact output of `map` and `assert`
- Step 6: the full `run` report (per-step PASS/FAIL) and the actual refs
- Step 7: the score line
- Step 8: whether `/metrics` responded
- Anything you had to fix, with the diff
- Stop and say so plainly if the browser would not start or CDP never connected

Do not fabricate any output. If a step did not run, say "not run".

---

## Shutting down

```bash
pkill -f "openwebhands serve"; pkill -f remote-debugging-port
```
