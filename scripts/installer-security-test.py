#!/usr/bin/env python3
"""Run installer against synthetic release assets; no downloads and no install outside temp."""
import hashlib
import os
from pathlib import Path
import platform
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent
PAYLOAD = b"new test executable\n"
GOOS = {"Linux": "linux", "Darwin": "darwin"}.get(platform.system())
GOARCH = {"x86_64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(platform.machine())
if not GOOS or not GOARCH:
    raise SystemExit("test runs on Linux or macOS amd64/arm64")
ASSET = f"openwebhands-{GOOS}-{GOARCH}"
MOCK = r'''#!/usr/bin/env python3
import hashlib, os, sys
from pathlib import Path
args=sys.argv[1:]; url=args[-1]
if '/releases/latest' in url:
    print('{"tag_name":"v-test"}'); raise SystemExit(0)
output=Path(args[args.index('-o')+1]); payload=b'new test executable\n'
if 'checksums-' in url:
    mode=os.environ['OWH_TEST_MODE']; asset=os.environ['OWH_TEST_ASSET']; digest=hashlib.sha256(payload).hexdigest()
    if mode=='missing': raise SystemExit(22)
    if mode=='malformed': output.write_text('not-a-hash '+asset+'\n')
    elif mode=='mismatch': output.write_text('0'*64+' '+asset+'\n')
    elif mode=='duplicate': output.write_text((digest+' '+asset+'\n')*2)
    elif mode=='wrong-name': output.write_text(digest+' '+asset+'-other\n')
    else: output.write_text(digest+' '+asset+'\n')
else: output.write_bytes(payload)
'''
with tempfile.TemporaryDirectory() as temp:
    base=Path(temp); mock=base/'mock'; mock.mkdir(); curl=mock/'curl'; curl.write_text(MOCK); curl.chmod(0o755)
    target=base/'install'; target.mkdir(); binary=target/'openwebhands'
    for mode in ('missing','malformed','mismatch','duplicate','wrong-name','valid'):
        binary.write_bytes(b'old executable')
        env={**os.environ,'PATH':str(mock)+os.pathsep+os.environ['PATH'],'OPENWEBHANDS_BIN_DIR':str(target),'OPENWEBHANDS_VERSION':'','GITHUB_TOKEN':'','OWH_TEST_ASSET':ASSET,'OWH_TEST_MODE':mode}
        p=subprocess.run(['sh',str(ROOT/'install.sh')],env=env,capture_output=True,text=True)
        if mode=='valid': assert p.returncode==0 and binary.read_bytes()==PAYLOAD, (mode,p.stdout,p.stderr)
        else: assert p.returncode!=0 and binary.read_bytes()==b'old executable', (mode,p.stdout,p.stderr)
        print('ok',mode)
