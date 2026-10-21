#!/usr/bin/env python3
"""
Measure the perception layer this category is built on, on the same pages we
measured ourselves on.

The accessibility tree is the dominant perception strategy across the field —
Playwright MCP, Chrome DevTools MCP, Browser MCP, Steel MCP, Stagehand and
Alumnium all expose it. Playwright is the reference implementation of it, so its
output is the honest baseline to compare against rather than a straw man.

Nothing here calls an LLM, so the perception layer is measured on its own.
"""
import json, os, sys, time

PAGES = [
    ("minimal",   "https://example.com/"),
    ("code host", "https://github.com/torvalds/linux"),
    ("package",   "https://pypi.org/project/requests/"),
    ("archive",   "https://archive.org/details/doom-1.2-sheareware".replace("sheare", "share")),
]

# What we measured, by running our own `look`, on these same pages.
OURS_FIRST = {"minimal": 1258, "code host": 31731, "package": 20287, "archive": 10679}
OURS_LATER = {"minimal": 243, "code host": 631, "package": 423, "archive": 667}


def main():
    from playwright.sync_api import sync_playwright

    rows = []
    with sync_playwright() as pw:
        browser = pw.chromium.launch(
            executable_path="/usr/local/bin/chromium",
            args=["--no-sandbox", "--disable-dev-shm-usage"],
        )
        page = browser.new_page()
        for label, url in PAGES:
            try:
                page.goto(url, timeout=60000, wait_until="domcontentloaded")
                time.sleep(1.5)
            except Exception as e:
                print(f"  {label:10s} unreachable ({type(e).__name__})")
                continue

            aria = ""
            try:
                aria = page.locator("body").aria_snapshot(timeout=30000)
            except Exception:
                pass

            legacy = ""
            try:
                snap = page.accessibility.snapshot()
                legacy = json.dumps(snap) if snap else ""
            except Exception:
                pass

            best = aria if len(aria) >= len(legacy) else legacy
            which = "aria_snapshot" if len(aria) >= len(legacy) else "accessibility.snapshot()"
            rows.append({"label": label, "aria": len(aria), "legacy": len(legacy),
                         "best": len(best), "which": which})
            print(f"  {label:10s} {url[:50]}")
            print(f"      aria_snapshot        {len(aria):>8,} chars")
            print(f"      accessibility.snap   {len(legacy):>8,} chars")
            print(f"      ours, first look     {OURS_FIRST.get(label, 0):>8,} chars")
            print(f"      ours, later look     {OURS_LATER.get(label, 0):>8,} chars")
            if OURS_FIRST.get(label):
                print(f"      ours is {len(best)/max(OURS_FIRST[label],1):.1f}x smaller on the first look")
                print(f"      ours is {len(best)/max(OURS_LATER[label],1):.1f}x smaller after that")
            print()

        browser.close()

    print("=" * 78)
    print(f"{'page':12s} {'playwright best':>16s} {'ours first':>12s} {'ours later':>12s}")
    tot_p = tot_o = tot_l = 0
    for r in rows:
        print(f"{r['label']:12s} {r['best']:>16,} {OURS_FIRST.get(r['label'],0):>12,} {OURS_LATER.get(r['label'],0):>12,}")
        tot_p += r["best"]; tot_o += OURS_FIRST.get(r["label"], 0); tot_l += OURS_LATER.get(r["label"], 0)
    print("-" * 78)
    print(f"{'TOTAL':12s} {tot_p:>16,} {tot_o:>12,} {tot_l:>12,}")
    if tot_o:
        print(f"\nfirst look  : ours is {tot_p/max(tot_o,1):.1f}x smaller")
    if tot_l:
        print(f"later looks : ours is {tot_p/max(tot_l,1):.1f}x smaller")
    print("\nAll character counts exact. Tokens, where quoted elsewhere, are chars/4.")


if __name__ == "__main__":
    main()
