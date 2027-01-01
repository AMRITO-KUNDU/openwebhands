#!/usr/bin/env python3
"""Check an exact release artifact on its native platform before publishing."""
import hashlib
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys

dist, goos, goarch, tag, smoke = sys.argv[1:]
dist = Path(dist).resolve()
asset = f"openwebhands-{goos}-{goarch}" + (".exe" if goos == "windows" else "")
binary = dist / asset
os_name = {"Windows": "windows", "Darwin": "darwin", "Linux": "linux"}[platform.system()]
arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}[platform.machine().lower()]
if (os_name, arch) != (goos, goarch):
    raise SystemExit(f"Native runner mismatch: {os_name}/{arch}, expected {goos}/{goarch}")
checksum_lines = (dist / f"checksums-{goos}-{goarch}.txt").read_text().splitlines()
pattern = rf"([0-9a-fA-F]{{64}})\s+\*?{re.escape(asset)}"
matches = [m.group(1).lower() for line in checksum_lines if (m := re.fullmatch(pattern, line))]
if len(matches) != 1:
    raise SystemExit("Missing, malformed or duplicate checksum")
hash = hashlib.sha256()
with binary.open("rb") as handle:
    for chunk in iter(lambda: handle.read(1024 * 1024), b""):
        hash.update(chunk)
digest = hash.hexdigest()
if digest != matches[0]:
    raise SystemExit("Release checksum mismatch")
if os_name != "windows":
    binary.chmod(0o755)
version = subprocess.check_output([str(binary), "version"], text=True, timeout=20).strip()
if version != "openwebhands " + tag.removeprefix("v"):
    raise SystemExit(f"Unexpected release version: {version}")
print(f"Verified {asset}: {version}, SHA-256 {digest}", flush=True)
if smoke.lower() == "true":
    candidates = [
        os.getenv("OPENWEBHANDS_EXECUTABLE_PATH"),
        shutil.which("google-chrome"), shutil.which("chromium"),
        "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
        str(Path(os.getenv("PROGRAMFILES", "C:/Program Files")) / "Google/Chrome/Application/chrome.exe"),
    ]
    chrome = next((c for c in candidates if c and Path(c).is_file()), None)
    if not chrome:
        raise SystemExit("Installed Chrome/Chromium is required for this native test")
    env = dict(os.environ, OPENWEBHANDS_EXECUTABLE_PATH=chrome)
    env.setdefault("OPENWEBHANDS_ARGS", "disable-dev-shm-usage")
    script = Path(__file__).with_name("agent-profile-smoke.py")
    subprocess.run([sys.executable, str(script), str(binary)], env=env, check=True, timeout=150)
else:
    print("Browser smoke not requested on this runner; checksum and native version checked.")
