# Pinned CLI behavior comparison

This benchmark runs actual OpenWebHands and Vercel agent-browser 0.45.1 CLI
processes against one local HTTP fixture with the same installed Chrome. It
records exact arguments, stdout/stderr, elapsed time, artifacts, binary hashes,
actual browser user agents/viewport and observed browser state. No AI model,
accounts, private pages or paid services are used.

Run it with installed binaries:

```sh
go build -trimpath -ldflags '-s -w' -o ./openwebhands ./apps/cli
npm install --prefix /tmp/ab --save-exact --no-audit --no-fund agent-browser@0.45.1
python3 benchmarks/ab-runtime/run.py --ab /tmp/ab/node_modules/.bin/agent-browser \
  --owh ./openwebhands --chrome /path/to/chrome --out ./benchmark-evidence
```

The standard GitHub-hosted workflow also runs on changes here or manual dispatch.
Artifacts retain exact outputs for seven days. The first measured run
([run 52479866208](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/52479866208))
tested 46 checks on each CLI before the advanced compatibility changes.
OpenWebHands passed 37; agent-browser passed 44, with two tab tests failing
because the harness supplied ordinal numbers instead of the returned stable
tab IDs. That harness defect is corrected here. The first run also disclosed
different effective default user agents and viewport heights despite matching
Chrome and window flags. Updated runs record actual values and normalize warm
capture viewport. The initial results are not a universal performance claim.

Coverage includes stable references, form input, navigation, visible state,
files, waits, storage, emulation, and tabs/frames. This is **not** all of upstream's
many advanced commands, a real-world site leaderboard, or a model benchmark.
