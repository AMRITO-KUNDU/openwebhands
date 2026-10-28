#!/usr/bin/env python3
"""Score openwebhands against a corpus of real pages.

"Works on 99 of 100 pages" is a claim, and a claim needs a number. This runs a
fixed corpus and reports a pass rate, per page, with the reason for every
failure. Extend PAGES with your own sites — that is the point: the corpus is the
spec, and a page that fails becomes a regression test.

    python3 scripts/corpus-test.py
    OPENWEBHANDS_BIN=./openwebhands python3 scripts/corpus-test.py

Each page is asked to do the ordinary things: go there, describe it, read it, and
locate something specific. A page passes only if every step works.
"""
import json, os, shutil, tempfile, subprocess, sys, time, urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BIN = os.environ.get("OPENWEBHANDS_BIN", os.path.join(ROOT, "openwebhands"))
CHROME = os.environ.get("OPENWEBHANDS_CHROME", "chromium")
PORT = int(os.environ.get("OPENWEBHANDS_LIVE_PORT", "8000"))
DEVNULL = subprocess.DEVNULL

# name, url, something that must be findable, and optional extra steps.
# An extra step is (args, a substring the output must contain).
PAGES = [
    ("example.com",       "https://example.com/",                       "Learn more", []),
    ("wikipedia",         "https://en.wikipedia.org/wiki/Web_browser",  "browser", []),
    ("github",            "https://github.com/",                        "Sign in", []),
    ("huggingface",       "https://huggingface.co/",                    "Models", []),
    ("pypi",              "https://pypi.org/project/requests/",         "Search", []),
    ("login form",        f"http://localhost:{PORT}/login.html",        "Sign in", [
        (["fill", "--target", "Email", "--value", "alice@example.com"], "filled"),
        (["fill", "--target", "Password", "--value", "hunter2"], "filled"),
        (["click", "--target", "Sign in"], "clicked"),
        (["assert", "window.__loggedIn === true"], "PASS"),
    ]),
    ("multi-step wizard", f"http://localhost:{PORT}/wizard.html",       "Next", [
        (["fill", "--target", "Address", "--value", "12 Test Street"], "filled"),
        (["click", "--target", "Next"], "clicked"),
        (["fill", "--target", "Card", "--value", "4242 4242 4242 4242"], "filled"),
        (["click", "--target", "Next"], "clicked"),
        (["click", "--target", "Place order"], "clicked"),
        (["assert", "window.__ordered === true"], "PASS"),
    ]),
    ("mock test",         f"http://localhost:{PORT}/quiz.html",         "Submit answers", [
        (["click", "--target", "Blink"], "clicked"),
        (["click", "--target", "display"], "clicked"),
        (["click", "--target", "Submit answers"], "clicked"),
        (["assert", "window.__score === 2"], "PASS"),
    ]),
    ("re-render",         f"http://localhost:{PORT}/rerender.html",     "Continue", [
        # The page rebuilds its panel, so the ref taken above dies. The click
        # must re-find the button by name rather than fail.
        (["click", "--target", "Shuffle"], "clicked"),
        (["click", "--target", "Continue"], "clicked"),
        (["assert", "window.__continued === true"], "PASS"),
    ]),
    ("new tab",           f"http://localhost:{PORT}/popup.html",        "Open the second page", [
        (["click", "--target", "Open the second page"], "followed a new tab"),
        (["assert", "document.title === 'openwebhands second page'"], "PASS"),
    ]),
    # A PDF has no elements, so there is nothing for `find` to locate; the point
    # of the entry is that it reads.
    ("pdf document",      f"http://localhost:{PORT}/sample.pdf",        "", []),
    ("download",          f"http://localhost:{PORT}/download.html",     "Download receipt", [
        (["download", "--target", "Download receipt"], "downloaded"),
    ]),
    ("ambiguous fixture", f"http://localhost:{PORT}/ambiguous.html",    "Submit", [
        (["click", "--target", "Submit"], "matches 2 elements"),
    ]),
    ("occluded fixture",  f"http://localhost:{PORT}/occluded.html",     "Publish", [
        (["click", "--target", "Publish"], "clicked"),
        (["assert", "window.__published === true"], "PASS"),
        (["click", "--target", "Blocked"], "covers it"),
        (["assert", "window.__blockedClicked !== true"], "PASS"),
    ]),
]


def wait_http(url, timeout=25):
    end = time.time() + timeout
    while time.time() < end:
        try:
            with urllib.request.urlopen(url, timeout=1) as r:
                return r.read().decode()
        except Exception:
            time.sleep(0.25)
    return None


def run(args, env, timeout=60):
    try:
        p = subprocess.run([BIN] + args, cwd=ROOT, env=env, capture_output=True,
                           text=True, timeout=timeout)
        return p.returncode, (p.stdout or "").strip(), (p.stderr or "").strip()
    except subprocess.TimeoutExpired:
        return 124, "", f"TIMED OUT after {timeout}s"


def main():
    if not os.path.exists(BIN):
        print(f"no binary at {BIN} — build it first")
        return 2

    srv = chrome = daemon = None
    rows = []
    try:
        srv = subprocess.Popen([sys.executable, "-m", "http.server", str(PORT),
                                "--directory", os.path.join(ROOT, "fixtures")],
                               stdout=DEVNULL, stderr=DEVNULL)
        # A fresh profile per run, deliberately. A reused one serves the fixtures
        # from cache, so a run after the first tests yesterday's HTML — which
        # showed up as a title assertion failing against a file that had already
        # been fixed on disk.
        profile = tempfile.mkdtemp(prefix="openwebhands-corpus-")
        chrome = subprocess.Popen([CHROME, "--headless=new", "--no-sandbox", "--disable-gpu",
                                   "--disable-dev-shm-usage", "--remote-debugging-port=9222",
                                   "--user-data-dir=" + profile, "about:blank"],
                                  stdout=DEVNULL, stderr=DEVNULL)
        ver = wait_http("http://127.0.0.1:9222/json/version")
        if not ver:
            print("Chrome did not start")
            return 1
        env = dict(os.environ)
        env["CDP_URL"] = json.loads(ver)["webSocketDebuggerUrl"]
        # Pinned to attach: this harness starts its own browser. The shipped
        # default is launch, which is verified separately.
        env["BROWSER_LAUNCH_MODE"] = "attach"

        # Resolve the socket the same way the daemon does: an explicit override,
        # then the platform temp dir. Hardcoding /tmp broke on Windows and
        # whenever TMPDIR is set.
        sock = os.environ.get("OPENWEBHANDS_SOCK") or os.path.join(
            tempfile.gettempdir(), "openwebhands.sock")
        if os.path.exists(sock):
            os.remove(sock)
        daemon = subprocess.Popen([BIN, "serve"], cwd=ROOT, env=env, stdout=DEVNULL, stderr=DEVNULL)
        end = time.time() + 15
        while time.time() < end and not os.path.exists(sock):
            time.sleep(0.2)

        only = os.environ.get("CORPUS_ONLY", "").strip().lower()
        pages = [p for p in PAGES if not only or only in p[0].lower() or only in p[1].lower()]

        print(f"{'page':22s} {'open':>5s} {'look':>5s} {'read':>5s} {'find':>5s}   result", flush=True)
        for name, url, needle, extras in pages:
            steps = []
            why = []
            t0 = time.time()

            # 70s was too tight for the heaviest real page: on a slow egress
            # path a many-subresource page like Wikipedia can legitimately take
            # 80s+ and still succeed. A timeout that fails a passing page is a
            # false negative, which is worse than a slow test.
            def step(label, args, ok_fn, timeout=180):
                rc, out, err = run(args, env, timeout)
                body = (out or err)
                ok = ok_fn(rc, out, err)
                steps.append(ok)
                why.append("" if ok else f"{label}: {body.splitlines()[0][:70] if body else 'no output'}")
                return body

            step("open", ["open", url], lambda rc, o, e: rc == 0)
            step("look", ["look"], lambda rc, o, e: rc == 0 and len(o) > 40)
            step("read", ["read"], lambda rc, o, e: rc == 0 and len(o) > 20)
            if needle:
                step("find", ["find", needle], lambda rc, o, e: rc == 0 and needle.lower() in o.lower())

            # Extra steps: the flow itself — fill, click through, assert.
            for args, want in extras:
                label = args[0]
                # A step that is *supposed* to be refused passes when it says why.
                if want in ("matches 2 elements", "covers it"):
                    rc, out, err = run(args, env, 70)
                    ok = rc != 0 and want in (out + err)
                    steps.append(ok)
                    why.append("" if ok else f"{label}: expected a refusal, got {(out or err)[:60]}")
                else:
                    step(label, args, lambda rc, o, e, w=want: rc == 0 and w in (o + e))

            took = time.time() - t0
            passed = all(steps)
            rows.append((name, passed, steps, took, " | ".join(w for w in why if w)))
            marks = " ".join(f"{'ok' if s else 'FAIL':>5s}" for s in steps)
            print(f"{name:22s} {marks}   {'PASS' if passed else 'FAIL'}  ({took:.0f}s)", flush=True)
    finally:
        for p in (daemon, chrome, srv):
            if p:
                p.terminate()
                try:
                    p.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    p.kill()
        if "profile" in dir():
            shutil.rmtree(profile, ignore_errors=True)

    print()
    passed = sum(1 for _, ok, _, _, _ in rows if ok)
    total = len(rows)
    pct = (100.0 * passed / total) if total else 0
    print(f"score: {passed}/{total} pages ({pct:.0f}%)", flush=True)
    for name, ok, steps, took, note in rows:
        if not ok:
            # Enough names for every step, including the per-page extras. With
            # only four, a failing extra step raised IndexError and the run died
            # before it could say WHY anything failed — the one thing a failing
            # test must not do.
            which = ["open", "look", "read", "find"] + [f"step{i}" for i in range(1, len(steps))]
            bad = [which[i] if i < len(which) else f"step{i}" for i, s in enumerate(steps) if not s]
            print(f"  FAILED {name}: {', '.join(bad)}  {note}", flush=True)
    return 0 if passed == total else 1


if __name__ == "__main__":
    sys.exit(main())
