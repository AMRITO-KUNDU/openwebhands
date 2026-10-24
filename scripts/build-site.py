#!/usr/bin/env python3
"""Generate the docs site.

    python3 scripts/build-site.py

One generator rather than fourteen hand-written files, because a site whose pages
disagree about the header is worse than no site. Every page gets the same nav, the
same footer and the same palette from one place.

The palette is sampled from the page this layout follows: pure white ground, black
text, and a single orange accent (#ED4304) used for the buttons and the footer
block. Two colours and a rule is the whole design; the rest is whitespace.

The copy is ours. The layout is the thing worth following — the words are not.
"""
import html, os, pathlib

OUT = pathlib.Path("docs")

BRAND = "OpenWebHands"
ACCENT = "#ED4304"
REPO = "https://github.com/AMRITO-KUNDU/openwebhands"

# ----------------------------------------------------------------- nav + footer
NAV = [
    ("Product", "product.html"),
    ("Solutions", "solutions.html"),
    ("Showcase", "showcase.html"),
    ("Resources", "resources.html"),
    ("Pricing", "pricing.html"),
    ("Docs", "index.html#docs"),
]

FOOTER = [
    ("Product", [
        ("The engine", "product.html#engine"),
        ("Perception", "product.html#perception"),
        ("Actions", "product.html#actions"),
        ("Recording", "product.html#recording"),
        ("Plugin architecture", "product.html#plugins"),
    ]),
    ("Integrations", [
        ("MCP server", "integrations.html#mcp"),
        ("CLI", "integrations.html#cli"),
        ("Go SDK", "integrations.html#sdk"),
        ("WebMCP", "integrations.html#webmcp"),
        ("Webhooks", "integrations.html#webhooks"),
    ]),
    ("Resources", [
        ("Documentation", "resources.html#docs"),
        ("Benchmarks", "index.html#benchmarks"),
        ("Changelog", "resources.html#changelog"),
        ("Deployment", "resources.html#deploy"),
        ("Security", "resources.html#security"),
    ]),
    ("Solutions", [
        ("Research", "solutions.html#research"),
        ("Forms and checkout", "solutions.html#forms"),
        ("Testing and QA", "solutions.html#testing"),
        ("Authenticated work", "solutions.html#auth"),
        ("Data extraction", "solutions.html#data"),
    ]),
    ("Showcase", [
        ("The demo", "showcase.html#demo"),
        ("Benchmarks", "showcase.html#benchmarks"),
        ("What people run", "showcase.html#runs"),
    ]),
    ("Company", [
        ("About", "company.html"),
        ("License", "license.html"),
        ("Contributing", "contributing.html"),
        ("Security", "security.html"),
        ("Contact", "company.html#contact"),
    ]),
    ("Connect", [
        ("GitHub", REPO),
        ("Issues", "company.html#contact"),
        ("Discussions", "company.html#contact"),
    ]),
    ("Comparisons", [
        ("vs Playwright MCP", "comparisons.html#playwright"),
        ("vs Chrome DevTools MCP", "comparisons.html#devtools"),
        ("vs browser-use", "comparisons.html#browser-use"),
        ("vs public-browser", "comparisons.html#public-browser"),
    ]),
]

CSS = """/* One palette, sampled from the layout this follows: white ground, black text,
   one orange accent. Nothing else is needed. */
:root{
  --ink:#000000; --muted:#3f3f3f; --faint:#8a8a8a;
  --bg:#ffffff; --line:#e8e8e8; --wash:#fafafa;
  --accent:#ED4304; --accent-ink:#ffffff;
  --sans:ui-sans-serif,-apple-system,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;
  --mono:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;
  --max:1180px;
}
*{box-sizing:border-box}
html{scroll-behavior:smooth}
body{margin:0;background:var(--bg);color:var(--ink);font-family:var(--sans);
     line-height:1.55;-webkit-font-smoothing:antialiased}
a{color:inherit;text-decoration:none}
.wrap{max-width:var(--max);margin:0 auto;padding:0 28px}
h1,h2,h3{letter-spacing:-.02em;line-height:1.08;margin:0}
h1{font-size:clamp(38px,5.6vw,64px);font-weight:800}
h2{font-size:clamp(28px,3.6vw,44px);font-weight:750}
h3{font-size:19px;font-weight:700}
p{margin:0}
.muted{color:var(--muted)}
.tiny{font-size:13.5px;color:var(--faint)}

/* nav */
nav{position:sticky;top:0;z-index:30;background:rgba(255,255,255,.9);
    backdrop-filter:blur(12px);border-bottom:1px solid var(--line)}
nav .wrap{display:flex;align-items:center;gap:30px;height:64px}
.brand{display:flex;align-items:center;gap:9px;font-weight:800;letter-spacing:-.4px;font-size:17px}
.brand .mark{width:22px;height:22px;display:block}
nav .links{display:flex;gap:24px;font-size:14.5px;color:var(--muted)}
nav .links a:hover{color:var(--ink)}
nav .right{margin-left:auto;display:flex;gap:10px;align-items:center;font-size:14.5px}
@media(max-width:900px){nav .links{display:none}}

.btn{display:inline-flex;align-items:center;gap:8px;border-radius:999px;
     padding:10px 20px;font-size:14.5px;font-weight:600;border:1px solid transparent;
     transition:.15s;cursor:pointer}
.btn.primary{background:var(--accent);color:var(--accent-ink)}
.btn.primary:hover{filter:brightness(.93)}
.btn.outline{border-color:var(--line);color:var(--ink)}
.btn.outline:hover{border-color:var(--ink)}
.btn.plain{color:var(--muted)}
.btn.plain:hover{color:var(--ink)}

/* hero */
header{padding:88px 0 64px;text-align:center}
header .sub{font-size:clamp(16px,2vw,19px);color:var(--muted);max-width:660px;margin:22px auto 0}
.cta{display:flex;gap:12px;justify-content:center;flex-wrap:wrap;margin-top:32px}

/* the band: a full-bleed accent strip, the loudest thing on the page */
.band{background:var(--accent);color:#fff;padding:56px 0;text-align:center}
.band h2{color:#fff}
.band p{color:rgba(255,255,255,.86);margin-top:14px;font-size:17px}

/* sections */
section{padding:84px 0;border-top:1px solid var(--line)}
section.plain{border-top:0}
.hl{background:var(--accent);color:#fff;padding:0 .14em;border-radius:.1em;
    box-decoration-break:clone;-webkit-box-decoration-break:clone;
    /* inline-block keeps the box to the cap height instead of the full line box,
       which is what made it sit oddly high on a 64px heading */
    display:inline-block;line-height:.92}
.kicker{font-family:var(--mono);font-size:12px;letter-spacing:1.6px;text-transform:uppercase;
        color:var(--accent);margin-bottom:14px}
.lead{color:var(--muted);font-size:17.5px;max-width:720px;margin-top:18px}

.split{display:grid;grid-template-columns:1fr 1fr;gap:56px;align-items:center}
.split.rev .txt{order:2}
@media(max-width:900px){.split{grid-template-columns:1fr;gap:34px}.split.rev .txt{order:0}}

.grid{display:grid;gap:20px;margin-top:44px}
.g2{grid-template-columns:repeat(2,1fr)}
.g3{grid-template-columns:repeat(3,1fr)}
@media(max-width:900px){.g2,.g3{grid-template-columns:1fr}}

.card{border:1px solid var(--line);border-radius:16px;padding:26px;background:#fff}
.card p{color:var(--muted);font-size:15px;margin-top:10px}
.card .n{font-family:var(--mono);font-size:12.5px;color:var(--accent);margin-bottom:14px}
.card code{font-family:var(--mono);font-size:13px;background:var(--wash);
           border:1px solid var(--line);border-radius:6px;padding:2px 6px}

.shot{border:1px solid var(--line);border-radius:18px;overflow:hidden;background:#fff}
.shot img{display:block;width:100%}

/* the strip of names */
.names{display:flex;gap:44px;justify-content:center;flex-wrap:wrap;align-items:center;
       color:var(--faint);font-size:15px;font-weight:600;padding:34px 0}
.names span{opacity:.85}

/* stats */
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:0;border:1px solid var(--line);
       border-radius:16px;overflow:hidden;margin-top:44px}
@media(max-width:900px){.stats{grid-template-columns:repeat(2,1fr)}}
.stat{padding:30px 24px;border-right:1px solid var(--line)}
.stat:last-child{border-right:0}
@media(max-width:900px){.stat:nth-child(2){border-right:0}}
.stat b{display:block;font-size:38px;font-weight:800;letter-spacing:-.03em;color:var(--accent)}
.stat small{display:block;color:var(--muted);font-size:13.5px;margin-top:10px}

/* code */
pre{background:var(--wash);border:1px solid var(--line);border-radius:14px;padding:18px 20px;
    overflow-x:auto;font-family:var(--mono);font-size:13.5px;color:var(--ink);margin:0}
pre .c{color:var(--faint)}

table{width:100%;border-collapse:collapse;font-size:15px;margin-top:36px}
th,td{text-align:left;padding:14px 16px;border-bottom:1px solid var(--line)}
th{color:var(--faint);font-weight:600;font-size:12.5px;text-transform:uppercase;letter-spacing:.7px}
td{color:var(--muted)}
td:first-child{color:var(--ink);font-weight:600}
.num{text-align:right;font-family:var(--mono)}

details{border:1px solid var(--line);border-radius:14px;padding:20px 22px;margin-bottom:12px}
details summary{cursor:pointer;font-weight:650;font-size:16.5px;list-style:none}
details summary::-webkit-details-marker{display:none}
details summary:before{content:"+";color:var(--accent);font-family:var(--mono);margin-right:12px}
details[open] summary:before{content:"–"}
details p{color:var(--muted);margin-top:12px;font-size:15px}

/* footer: the orange block, with the sitemap in it */
footer{background:var(--accent);color:#fff;padding:64px 0 40px;margin-top:0}
footer .cols{display:grid;grid-template-columns:repeat(4,1fr);gap:32px 24px}
@media(max-width:900px){footer .cols{grid-template-columns:repeat(2,1fr)}}
footer h4{font-size:13px;text-transform:uppercase;letter-spacing:1px;margin:0 0 14px;
          color:rgba(255,255,255,.75);font-weight:700}
footer a{display:block;padding:5px 0;font-size:14.5px;color:rgba(255,255,255,.92)}
footer a:hover{color:#fff;text-decoration:underline}
.fin{display:flex;justify-content:space-between;gap:20px;flex-wrap:wrap;align-items:center;
     border-top:1px solid rgba(255,255,255,.28);margin-top:48px;padding-top:26px;
     font-size:14px;color:rgba(255,255,255,.85)}
.wordmark{font-size:clamp(48px,10vw,120px);font-weight:900;letter-spacing:-.05em;
          line-height:.9;color:rgba(255,255,255,.16);margin-bottom:28px}
"""


def head(title, desc):
    return f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{html.escape(title)}</title>
<meta name="description" content="{html.escape(desc)}">
<link rel="icon" href="assets/logo.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="assets/logo.svg">
<meta name="theme-color" content="#ED4304">
<link rel="stylesheet" href="style.css">
</head>
<body>
"""


def nav_html(here):
    links = "".join(
        f'<a href="{href}"{" style=\"color:var(--ink);font-weight:600\"" if href == here else ""}>{html.escape(label)}</a>'
        for label, href in NAV)
    return f"""<nav><div class="wrap">
  <a class="brand" href="index.html"><img class="mark" src="assets/logo.svg" alt="" width="22" height="22">{BRAND}</a>
  <div class="links">{links}</div>
  <div class="right">
    <a class="btn plain" href="{REPO}">GitHub</a>
    <a class="btn primary" href="index.html#install">Start for free</a>
  </div>
</div></nav>
"""


def footer_html():
    cols = ""
    for title, items in FOOTER:
        links = "".join(f'<a href="{h}">{html.escape(l)}</a>' for l, h in items)
        cols += f'<div><h4>{html.escape(title)}</h4>{links}</div>'
    return f"""<footer><div class="wrap">
  <div class="wordmark">{BRAND}</div>
  <div class="cols">{cols}</div>
  <div class="fin">
    <div>The agent brings the judgement. {BRAND} brings the hands.</div>
    <div>Apache-2.0 · © 2026 Amrito Kundu</div>
  </div>
</div></footer>
</body></html>
"""


def page(path, title, desc, body, here=None):
    doc = head(title, desc) + nav_html(here or path) + body + footer_html()
    (OUT / path).write_text(doc, encoding="utf-8")
    return path


INSTALL = """<pre><span class="c"># Linux, amd64 or arm64. Verifies the checksum.</span>
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/master/install.sh | sh</pre>"""

# --------------------------------------------------------------------- content
INDEX = f"""
<header><div class="wrap">
  <h1>Your agent reads<br>the page. <span class="hl">Once.</span></h1>
  <p class="sub">Every browser tool re-sends the whole page on every step.
     {BRAND} describes it once, then reports only what changed — so context stops
     growing with the square of the steps.</p>
  <div class="cta">
    <a class="btn primary" href="#install">Start for free</a>
    <a class="btn outline" href="showcase.html">See the benchmarks</a>
  </div>
  <p class="tiny" style="margin-top:18px">Apache-2.0 · one binary · no runtime · no cloud account · no API key</p>
</div></header>

<div class="wrap"><div class="shot"><img src="assets/demo.gif" alt="The demo: open a page, describe it, describe it again for 605 characters"></div>
<p class="tiny" style="text-align:center;margin-top:14px">The whole idea in one command. <code>openwebhands demo</code>.</p></div>

<div class="wrap"><div class="names">
  <span>Works with</span><span>Claude Code</span><span>Codex</span><span>Cursor</span>
  <span>Hermes</span><span>MCP</span><span>CLI</span><span>Go SDK</span>
</div></div>

<section id="why"><div class="wrap">
  <p class="kicker">The one idea</p>
  <h2 style="margin-bottom:34px">The page is paid for once, not once per step.</h2>
  <div class="shot" style="margin-bottom:44px"><img src="assets/benchmark.svg" alt="{BRAND} against four rivals: payload per look on four sites"></div>
  <div class="split">
    <div class="txt">
      <p class="kicker">In practice</p>
      <h2>36,853 characters, then 605.</h2>
      <p class="lead">A second look at <code>github.com/torvalds/linux</code> costs
        <strong>605 characters instead of 36,853</strong> — 61× smaller, because nothing
        had changed. That is the whole product, and it is measured rather than asserted.</p>
    </div>
    <div class="shot"><img src="assets/demo.gif" alt="The demo: open a page, describe it, describe it again for 605 characters"></div>
  </div>
  <div class="stats">
    <div class="stat"><b>61×</b><small>smaller on a second look, unchanged page</small></div>
    <div class="stat"><b>45.9×</b><small>smaller than Playwright MCP on Wikipedia</small></div>
    <div class="stat"><b>13</b><small>tools in the default MCP surface</small></div>
    <div class="stat"><b>0</b><small>secrets in the payload, on a page with a card field</small></div>
  </div>
</div></section>

<section><div class="wrap">
  <div class="split rev">
    <div class="txt">
      <p class="kicker">Perception</p>
      <h2>See what your agent can act on.</h2>
      <p class="lead">The page in reading order: what each element is, its state, and what it
        will do — in words rather than syntax. Compact mode returns only the things you can
        act on, one line each.</p>
    </div>
    <div class="shot"><img src="assets/demo.gif" alt="A page described as structure"></div>
  </div>
</div></section>

<section><div class="wrap">
  <p class="kicker">Actions</p>
  <h2>Every action a real page needs.</h2>
  <p class="lead">Act on elements by name, not by pixels — so a redesign does not break the
    flow.</p>
  <div class="grid g3">
    <div class="card"><div class="n">01</div><h3>Click by name</h3><p><code>click "Sign in"</code>. No ref to carry between calls, and an ambiguous name is refused rather than guessed.</p></div>
    <div class="card"><div class="n">02</div><h3>Fill and submit</h3><p>Forms, file uploads, downloads, keyboard chords, and a form that only submits on a keystroke.</p></div>
    <div class="card"><div class="n">03</div><h3>Hover, drag, scroll</h3><p>A menu that opens on hover, a slider you drag, the part of the page below the fold.</p></div>
    <div class="card"><div class="n">04</div><h3>Read and see</h3><p>The readable text, or an annotated PNG with every actionable element boxed and labelled.</p></div>
    <div class="card"><div class="n">05</div><h3>Clear challenges</h3><p>A Cloudflare interstitial, or a reCAPTCHA / hCaptcha / Turnstile checkbox — no solver account needed.</p></div>
    <div class="card"><div class="n">06</div><h3>Hand off to a person</h3><p>When something needs a human it asks, with a live crop of the QR or code field, rather than pretending.</p></div>
  </div>
</div></section>

<section><div class="wrap">
  <p class="kicker">Use cases</p>
  <h2>Anything you can do in a browser, your agent can too.</h2>
  <p class="lead">Eight jobs, and the reason each one is cheaper here than it is elsewhere.</p>
  <div class="grid g3">
    <div class="card"><h3>Multi-page research</h3><p>A research agent visits the same page twice more often than anyone admits. The second visit costs the difference.</p><div style="margin-top:18px"><a class="btn outline" href="solutions.html#research">See how</a></div></div>
    <div class="card"><h3>Forms and checkout</h3><p>Every field addressed by its visible name, and a step that fails naming the step rather than the batch.</p><div style="margin-top:18px"><a class="btn outline" href="solutions.html#forms">See how</a></div></div>
    <div class="card"><h3>Catch broken flows</h3><p>Console errors, failed requests and dialogs surfaced rather than left for the agent to notice.</p><div style="margin-top:18px"><a class="btn outline" href="solutions.html#testing">See how</a></div></div>
    <div class="card"><h3>Behind a login</h3><p>Values a field holds are redacted out of everything the model sees — including the text child of the field.</p><div style="margin-top:18px"><a class="btn outline" href="solutions.html#auth">See how</a></div></div>
    <div class="card"><h3>Data extraction</h3><p>The readable content a person would take away, or every node as an object with its role, name, state and depth.</p><div style="margin-top:18px"><a class="btn outline" href="solutions.html#data">See how</a></div></div>
    <div class="card"><h3>Unblock a stuck agent</h3><p>When a step needs a person it asks, with a live crop of the QR or code field, rather than pretending.</p><div style="margin-top:18px"><a class="btn outline" href="product.html#actions">See how</a></div></div>
    <div class="card"><h3>Run it unattended</h3><p>Recording to MP4, signed webhooks, and an SSE stream, so a run nobody watched is still a run you can read.</p><div style="margin-top:18px"><a class="btn outline" href="product.html#recording">See how</a></div></div>
    <div class="card"><h3>Keep the data at home</h3><p>No account, no telemetry, nothing reaching out. It works air-gapped, and the cookies never leave your machine.</p><div style="margin-top:18px"><a class="btn outline" href="pricing.html">See how</a></div></div>
  </div>
  <div class="cta" style="justify-content:flex-start;margin-top:36px">
    <a class="btn primary" href="#install">Start for free</a>
    <a class="btn outline" href="showcase.html">See the benchmarks</a>
  </div>
</div></section>

<div class="band"><div class="wrap">
  <h2>Zero setup. Real results.</h2>
  <p>One binary, a Chrome, and a command. No account, no cloud, nothing reaching out.</p>
  <div class="cta" style="margin-top:26px">
    <a class="btn" style="background:#fff;color:var(--accent)" href="#install">Start for free</a>
    <a class="btn outline" style="border-color:rgba(255,255,255,.5);color:#fff" href="product.html">How it works</a>
  </div>
</div></div>

<section id="benchmarks"><div class="wrap">
  <p class="kicker">Benchmarks</p>
  <h2>Four sites, five rivals, one browser.</h2>
  <p class="lead">Each tool was driven over its own protocol on the same Chrome at the same
    viewport. None of them needed an LLM — a page description is made by the browser layer,
    and that is the layer under test.</p>
  <table>
    <thead><tr><th>site</th><th class="num">{BRAND}</th><th class="num">browser-use</th><th class="num">public-browser</th><th class="num">Chrome DevTools MCP</th><th class="num">Playwright MCP</th></tr></thead>
    <tbody>
      <tr><td>google.com</td><td class="num">1,849</td><td class="num">1,140</td><td class="num">2,832</td><td class="num">3,390</td><td class="num">4,095</td></tr>
      <tr><td>bing.com</td><td class="num">1,701</td><td class="num">2,648</td><td class="num">1,940</td><td class="num">2,434</td><td class="num">5,745</td></tr>
      <tr><td>wikipedia.org</td><td class="num">2,987</td><td class="num">9,762</td><td class="num">6,912</td><td class="num">108,548</td><td class="num">137,095</td></tr>
      <tr><td>github.com</td><td class="num">4,769</td><td class="num">3,586</td><td class="num">6,982</td><td class="num">22,280</td><td class="num">48,045</td></tr>
    </tbody>
  </table>
  <p class="tiny" style="margin-top:18px">Payload per look, in characters. Lower is better. One sample
    per site; live pages move. Every server got one warm-up navigation before measuring.</p>
</div></section>

<section id="install"><div class="wrap">
  <div class="split">
    <div class="txt">
      <p class="kicker">Install</p>
      <h2>One command. No toolchain.</h2>
      <p class="lead">Downloads the prebuilt binary, verifies the published checksum, and stops
        if it does not match. It needs Chrome or Chromium on the machine, and that is the whole
        dependency list.</p>
      <div class="cta" style="justify-content:flex-start;margin-top:26px">
        <a class="btn primary" href="resources.html#deploy">Deploy it</a>
        <a class="btn outline" href="{REPO}">Read the source</a>
      </div>
    </div>
    <div>{INSTALL}</div>
  </div>
</div></section>

<section id="docs"><div class="wrap">
  <p class="kicker">Documentation</p>
  <h2>Everything, on one page each.</h2>
  <div class="grid g3">
    <a class="card" href="product.html"><h3>Product</h3><p>The engine, perception, actions, recording, and the plugin architecture.</p></a>
    <a class="card" href="solutions.html"><h3>Solutions</h3><p>Research, forms and checkout, testing, authenticated work, data extraction.</p></a>
    <a class="card" href="integrations.html"><h3>Integrations</h3><p>MCP server, CLI, Go SDK, WebMCP, and webhooks.</p></a>
    <a class="card" href="comparisons.html"><h3>Comparisons</h3><p>Against Playwright MCP, Chrome DevTools MCP, browser-use and public-browser.</p></a>
    <a class="card" href="resources.html"><h3>Resources</h3><p>Guides, deployment, the changelog, and the security policy.</p></a>
    <a class="card" href="showcase.html"><h3>Showcase</h3><p>The demo, the benchmarks, and what people run.</p></a>
  </div>
</div></section>
"""


def simple(path, title, desc, kicker, h2, lead, blocks, here=None):
    """A subpage: one intro, then whatever blocks it needs."""
    return page(path, title, desc, f"""
<header style="padding:72px 0 48px;text-align:left"><div class="wrap">
  <p class="kicker">{kicker}</p>
  <h1 style="font-size:clamp(32px,4.4vw,52px)">{h2}</h1>
  <p class="lead">{lead}</p>
</div></header>
{blocks}
""", here)


PRODUCT = """
<section class="plain" id="engine"><div class="wrap">
  <p class="kicker">The engine</p><h2>One binary, a real Chrome, and no meter.</h2>
  <p class="lead">There is no planner, no autonomous task runner, and no built-in model.
    Your agent decides; OpenWebHands perceives and acts. That is enforced by a test rather
    than by intention.</p>
  <div class="grid g3">
    <div class="card"><h3>Real Chrome</h3><p>Driven over the Chrome DevTools Protocol, not a headless reimplementation. What works in your browser works here.</p></div>
    <div class="card"><h3>Element targeting</h3><p>Acts on elements, not pixels — so a redesign does not break a flow, and there is no cursor to animate.</p></div>
    <div class="card"><h3>Self-hosted</h3><p>No account, no telemetry, no license check. Nothing reaches out, which is why it works air-gapped.</p></div>
  </div>
</div></section>
<section id="perception"><div class="wrap">
  <p class="kicker">Perception</p><h2>Describe it once. Then only what changed.</h2>
  <p class="lead">The first look describes the whole page. Every look after that reports the
    difference, because after an action that is the only part the caller does not already know.</p>
  <div class="grid g2">
    <div class="card"><h3>Structure</h3><p>Reading order, role, name, value, state and the action each element will take — in words.</p></div>
    <div class="card"><h3>Compact</h3><p>Only what can be acted on, one line each. The cheapest way to see what a page offers.</p></div>
  </div>
</div></section>
<section id="actions"><div class="wrap">
  <p class="kicker">Actions</p><h2>Every action a real page needs.</h2>
  <div class="grid g3">
    <div class="card"><h3>Click, hover, drag</h3><p>By name, with the destination carried when it matters.</p></div>
    <div class="card"><h3>Fill, select, upload</h3><p>Forms, file inputs, and what a page hands back.</p></div>
    <div class="card"><h3>Keys and scroll</h3><p>Chords, Enter, Escape, Tab, and the part of the page below the fold.</p></div>
    <div class="card"><h3>Tabs and dialogs</h3><p>A click that opens a window is followed; a dialog is reported rather than swallowed.</p></div>
    <div class="card"><h3>Download and PDF</h3><p>What a click produces, and a page exported as a document.</p></div>
    <div class="card"><h3>Eval and assert</h3><p>Reach the page directly, and prove a state rather than assume it.</p></div>
  </div>
</div></section>
<section id="recording"><div class="wrap">
  <p class="kicker">Recording and reporting</p><h2>The run nobody was watching.</h2>
  <p class="lead">A live view is for watching. This is the other half: the session that died at
    2am, and the step that quietly did the wrong thing.</p>
  <div class="grid g3">
    <div class="card"><h3>Session recording</h3><p>Frames to disk with a manifest, and an MP4 when ffmpeg is present.</p></div>
    <div class="card"><h3>Webhooks</h3><p>Signed POSTs on every action, with a bounded queue so a slow endpoint cannot stall a click.</p></div>
    <div class="card"><h3>An event stream</h3><p>SSE, for a person watching: a browser tab, a terminal, a progress bar.</p></div>
  </div>
</div></section>
<section id="plugins"><div class="wrap">
  <p class="kicker">Architecture</p><h2>Every capability is a plugin.</h2>
  <p class="lead">The browser, the mapper, the extraction and the protocol all sit behind an
    interface in <code>contracts</code>. Swapping one is a line in <code>go.work</code>, not a
    refactor.</p>
  <div>{INSTALL}</div>
</div></section>
"""

SOLUTIONS = """
<section class="plain" id="research"><div class="wrap">
  <div class="split"><div class="txt">
    <p class="kicker">Research</p><h2>Multi-page reading without the re-reading.</h2>
    <p class="lead">A research agent visits the same page twice more often than anyone admits.
      The second visit costs the difference, which on a dense page is a fraction of the first.</p>
  </div><div class="card"><h3>What it looks like</h3><p>Wikipedia: 2,987 characters for us, 9,762 for browser-use, 137,095 for Playwright MCP.</p></div></div>
</div></section>
<section id="forms"><div class="wrap">
  <div class="split rev"><div class="txt">
    <p class="kicker">Forms and checkout</p><h2>Fill it, submit it, prove it landed.</h2>
    <p class="lead">Every field is addressed by its visible name. A step that fails names the
      step rather than the whole batch, and <code>assert</code> proves the state instead of
      assuming it.</p>
  </div><div class="card"><h3>Covered by the task suite</h3><p>Login, a three-step checkout, and an ambiguous click — all pass, 9/9.</p></div></div>
</div></section>
<section id="testing"><div class="wrap">
  <div class="split"><div class="txt">
    <p class="kicker">Testing and QA</p><h2>A browser that says what it is throwing.</h2>
    <p class="lead">Console errors, failed requests and dialogs are surfaced rather than left
      for the agent to notice. A page that throws will misbehave, and you find out now.</p>
  </div><div class="card"><h3>Deterministic by construction</h3><p>Elements are addressed by name and role, so a class rename does not turn a passing test into a failing one.</p></div></div>
</div></section>
<section id="auth"><div class="wrap">
  <div class="split rev"><div class="txt">
    <p class="kicker">Authenticated work</p><h2>Sign in without leaking the secret.</h2>
    <p class="lead">Values a field holds are redacted out of everything the model sees —
      including the text child of the field, which is where a card number was still being read
      from after the field itself had been cleared.</p>
  </div><div class="card"><h3>And a real finding</h3><p>browser-use's payload contains a card number in full, in the attribute string. Ours contains no secret at all.</p></div></div>
</div></section>
<section id="data"><div class="wrap">
  <div class="split"><div class="txt">
    <p class="kicker">Data extraction</p><h2>The page as text, not as a DOM dump.</h2>
    <p class="lead">The readable content a person would take away, or every node as an object
      with its role, name, value, state, action and depth.</p>
  </div><div class="card"><h3>Both, on request</h3><p><code>read</code> for the content, <code>objects</code> for the whole tree.</p></div></div>
</div></section>
"""

SHOWCASE = f"""
<section class="plain" id="demo"><div class="wrap">
  <p class="kicker">The demo</p><h2>What it is, in one command.</h2>
  <div class="shot"><img src="assets/demo.gif" alt="openwebhands demo"></div>
  <div style="margin-top:26px">{INSTALL}</div>
</div></section>
<section id="benchmarks"><div class="wrap">
  <p class="kicker">Benchmarks</p><h2>Measured, not asserted.</h2>
  <div class="shot"><img src="assets/benchmark.svg" alt="Benchmark chart"></div>
  <table>
    <thead><tr><th>site</th><th class="num">{BRAND}</th><th class="num">browser-use</th><th class="num">public-browser</th><th class="num">Chrome DevTools MCP</th><th class="num">Playwright MCP</th></tr></thead>
    <tbody>
      <tr><td>google.com</td><td class="num">1,849</td><td class="num">1,140</td><td class="num">2,832</td><td class="num">3,390</td><td class="num">4,095</td></tr>
      <tr><td>bing.com</td><td class="num">1,701</td><td class="num">2,648</td><td class="num">1,940</td><td class="num">2,434</td><td class="num">5,745</td></tr>
      <tr><td>wikipedia.org</td><td class="num">2,987</td><td class="num">9,762</td><td class="num">6,912</td><td class="num">108,548</td><td class="num">137,095</td></tr>
      <tr><td>github.com</td><td class="num">4,769</td><td class="num">3,586</td><td class="num">6,982</td><td class="num">22,280</td><td class="num">48,045</td></tr>
    </tbody>
  </table>
</div></section>
<section id="runs"><div class="wrap">
  <p class="kicker">What people run</p><h2>Nothing to hide, and nothing invented.</h2>
  <p class="lead">There is no customer wall here, because there are no customers yet. What
    there is instead is a reproducible benchmark, a corpus of hard fixtures that passes 9/9,
    and a task suite that passes 9/9 — all of which you can run yourself in an afternoon.</p>
</div></section>
"""

RESOURCES = f"""
<section class="plain" id="docs"><div class="wrap">
  <p class="kicker">Documentation</p><h2>The guides.</h2>
  <div class="grid g3">
    <a class="card" href="product.html"><h3>Product</h3><p>How the engine is put together.</p></a>
    <a class="card" href="integrations.html"><h3>Integrations</h3><p>MCP, CLI, SDK, WebMCP, webhooks.</p></a>
    <a class="card" href="comparisons.html"><h3>Comparisons</h3><p>Against the four tools you would otherwise use.</p></a>
  </div>
</div></section>
<section id="deploy"><div class="wrap">
  <p class="kicker">Deployment</p><h2>Run it where you run things.</h2>
  <p class="lead">One binary and a Chrome. Start unauthenticated, then add the token, then
    pick a host — and read the memory number first, because it rules out most free tiers.</p>
  <table>
    <thead><tr><th>host</th><th>free tier</th><th>will it run a browser?</th></tr></thead>
    <tbody>
      <tr><td>Oracle Cloud Always Free</td><td>4 ARM cores, 24 GB, always free</td><td>Yes</td></tr>
      <tr><td>Hugging Face Spaces</td><td>Docker space, 2 vCPU, 16 GB</td><td>Yes</td></tr>
      <tr><td>Fly.io</td><td>small shared VMs</td><td>Only with more memory</td></tr>
      <tr><td>Render</td><td>512 MB</td><td>No — Chrome would be killed</td></tr>
    </tbody>
  </table>
  <p class="tiny" style="margin-top:16px">A headless Chromium with a page open sits around 1.4 GB. That single number decides the host.</p>
</div></section>
<section id="changelog"><div class="wrap">
  <p class="kicker">Changelog</p><h2>What changed, and why.</h2>
  <p class="lead">Every commit message in this repository explains the cause rather than the
    diff — including the three failures the release pipeline had, each visible only after the
    one before it was fixed.</p>
  <div class="cta" style="justify-content:flex-start"><a class="btn outline" href="{REPO}/commits/master">Read the history</a></div>
</div></section>
<section id="security"><div class="wrap">
  <p class="kicker">Security</p><h2>Report it privately.</h2>
  <p class="lead">Security problems go to the policy in <code>SECURITY.md</code> rather than a
    public issue. What is already known: values a sensitive field holds are redacted out of
    everything the model sees, and every token is compared in constant time with no early
    exit.</p>
</div></section>
"""

PRICING = f"""
<section class="plain"><div class="wrap">
  <p class="kicker">Pricing</p><h2>Free. There is no second tier.</h2>
  <p class="lead">{BRAND} is Apache-2.0 and runs on your hardware. There is no account, no
    metering and no license check, so there is nothing to charge for.</p>
  <div class="grid g2">
    <div class="card"><div class="n">SELF-HOSTED</div><h3>Free, forever</h3>
      <p>Every capability, unlimited sessions, unlimited pages. You supply the machine and the Chrome.</p>
      <div style="margin-top:20px"><a class="btn primary" href="index.html#install">Install it</a></div></div>
    <div class="card"><div class="n">WHAT YOU BUY ELSEWHERE</div><h3>Infrastructure</h3>
      <p>Residential proxies, managed stealth, browser pools and CAPTCHA solving at scale are
        networks and accounts, not code. This project clears the two challenge types that need
        no account, and leaves the rest to you.</p></div>
  </div>
  <div style="margin-top:52px">
    <p class="kicker">Why free</p>
    <p class="lead">Because the part that costs money in this category is not the browser
      layer. Charging for the layer would put a meter between you and a thing that runs on
      your own machine.</p>
  </div>
</div></section>
"""

COMPANY = f"""
<section class="plain"><div class="wrap">
  <p class="kicker">Company</p><h2>One maintainer, in the open.</h2>
  <p class="lead">{BRAND} is pre-1.0 and built in the open. Interfaces may change between minor
    versions until 1.0, and the README says which parts are compile-verified but not yet run
    live.</p>
  <div class="grid g3">
    <div class="card"><h3>License</h3><p>Apache-2.0. Use it, fork it, ship it.</p></div>
    <div class="card"><h3>Contributing</h3><p>See <code>CONTRIBUTING.md</code>. Report security problems privately.</p></div>
    <div class="card"><h3>Citation</h3><p>If you use it in research, cite it. The BibTeX is in the README.</p></div>
  </div>
</div></section>
<section id="contact"><div class="wrap">
  <p class="kicker">Contact</p><h2>Issues and discussions.</h2>
  <p class="lead">Bugs go to issues, questions go to discussions, and security problems go
    through the policy.</p>
  <div class="cta" style="justify-content:flex-start">
    <a class="btn primary" href="{REPO}/issues">Open an issue</a>
    <a class="btn outline" href="{REPO}/discussions">Discussions</a>
  </div>
</div></section>
"""

INTEGRATIONS = f"""
<section class="plain" id="mcp"><div class="wrap">
  <p class="kicker">MCP server</p><h2>Point your agent at it.</h2>
  <p class="lead">Over stdio or Streamable HTTP, 13 tools by default and 39 when you ask for
    them. The default surface is 17% smaller than browser-use's and 4–6× smaller than the
    rest.</p>
  <div>{INSTALL}</div>
</div></section>
<section id="cli"><div class="wrap">
  <p class="kicker">CLI</p><h2>From a shell or a script.</h2>
  <div>{INSTALL}</div>
  <div class="grid g2" style="margin-top:26px">
    <div class="card"><h3>And a skill file</h3><p>Microsoft's own Playwright MCP team now points coding agents at CLI plus skills, because a command avoids loading a large tool schema. This ships both.</p></div>
    <div class="card"><h3>Every command documents itself</h3><p><code>openwebhands --help</code> lists the verbs, and the skill file is the reference the agent reads.</p></div>
  </div>
</div></section>
<section id="sdk"><div class="wrap">
  <p class="kicker">Go SDK</p><h2>Put the engine inside something.</h2>
  <div><pre>import <span style="color:var(--accent)">"openwebhands/contracts"</span></pre></div>
</div></section>
<section id="webmcp"><div class="wrap">
  <p class="kicker">WebMCP</p><h2>The page's own tools, offered to agents.</h2>
  <p class="lead">List what a site exposes through <code>navigator.modelContext</code>, and
    call it — cheaper and steadier than driving the UI that wraps it. The API is still moving,
    so the probe asks for every name it has been given rather than assuming one.</p>
</div></section>
<section id="webhooks"><div class="wrap">
  <p class="kicker">Webhooks</p><h2>Tell your backend, without polling.</h2>
  <p class="lead">Signed POSTs on every action, with the drop count carried on every payload —
    because a silent drop is how you conclude your webhook works when it does not.</p>
</div></section>
"""

COMPARISONS = f"""
<section class="plain"><div class="wrap">
  <p class="kicker">Comparisons</p><h2>Against the tools you would otherwise use.</h2>
  <p class="lead">Every number here was measured in the same sandbox, on the same Chrome, at
    the same viewport, over each tool's own protocol. None of them needed an LLM.</p>
</div></section>
<section id="playwright"><div class="wrap">
  <div class="split"><div class="txt">
    <p class="kicker">vs Playwright MCP</p><h2>45.9× smaller on a dense page.</h2>
    <p class="lead">Playwright MCP returns the full accessibility snapshot on every call, so
      context grows with the step count. On Wikipedia that is 137,095 characters against our
      2,987.</p>
  </div><div class="card"><h3>Where it wins</h3><p>It is faster to return one pre-built snapshot, and it drives Firefox and WebKit as well as Chrome.</p></div></div>
</div></section>
<section id="devtools"><div class="wrap">
  <div class="split rev"><div class="txt">
    <p class="kicker">vs Chrome DevTools MCP</p><h2>36.3× smaller, and no secrets in the payload.</h2>
    <p class="lead">Chrome DevTools MCP is debugging-first: performance traces, heap snapshots,
      Lighthouse. Excellent at that, and it sends the whole page every time.</p>
  </div><div class="card"><h3>Where it wins</h3><p>It answers in 0.04s where we take 0.11s, because it returns one snapshot and we run the tree, the bounds pass and the delta.</p></div></div>
</div></section>
<section id="browser-use"><div class="wrap">
  <div class="split"><div class="txt">
    <p class="kicker">vs browser-use</p><h2>It owns the loop. We do not.</h2>
    <p class="lead">browser-use is an agent: give it a goal and it plans. This is the layer an
      agent drives. On Wikipedia our payload is 3.3× smaller; on google.com and github.com
      theirs is smaller than ours.</p>
  </div><div class="card"><h3>And one real difference</h3><p>Their payload contains a card number in full, in the attribute string. Ours contains no secret at all.</p></div></div>
</div></section>
<section id="public-browser"><div class="wrap">
  <div class="split rev"><div class="txt">
    <p class="kicker">vs public-browser</p><h2>A summary against the page.</h2>
    <p class="lead">public-browser returns a downsampled view — 7,157 characters for a page we
      describe in 36,853. It is a summary, and says so. We describe all of it once, and then
      stop paying.</p>
  </div><div class="card"><h3>Where it wins</h3><p>The first look, on a page you only ever visit once. Ours is cheaper from the second look onward.</p></div></div>
</div></section>
"""


LICENSE_PAGE = """
<section class="plain"><div class="wrap">
  <p class="kicker">License</p><h2>Apache-2.0.</h2>
  <p class="lead">Use it, fork it, ship it, sell what you build with it. The full text ships in
    the repository as <code>LICENSE</code>: the standard Apache License 2.0, with no additions
    and no exceptions.</p>
  <div class="grid g2" style="margin-top:36px">
    <div class="card"><h3>What you may do</h3><p>Use it commercially, modify it, distribute it, and use it privately — with no account, no key and no fee.</p></div>
    <div class="card"><h3>What it asks</h3><p>Keep the copyright notice and the license text with any distribution, and state what you changed. There is no warranty.</p></div>
  </div>
</div></section>
"""

CONTRIBUTING_PAGE = """
<section class="plain"><div class="wrap">
  <p class="kicker">Contributing</p><h2>Send a patch.</h2>
  <p class="lead">Issues and pull requests are welcome. The one house rule worth knowing before
    you write anything: <strong>a commit message explains the cause, not the diff</strong>.
    Several of the messages in this repository describe a bug that was only visible after the
    one before it was fixed, and that is the part worth writing down.</p>
  <div class="grid g3" style="margin-top:36px">
    <div class="card"><h3>Before you start</h3><p>Read <code>AGENTS.md</code> — the working notes for contributors and coding agents, including the invariants the tests enforce.</p></div>
    <div class="card"><h3>Tests</h3><p><code>scripts/live-test.py</code> drives a real Chrome end to end; <code>scripts/corpus-test.py</code> runs the hard fixtures. Both should be green.</p></div>
    <div class="card"><h3>Security</h3><p>Report a vulnerability through the security policy, never in a public issue.</p></div>
  </div>
</div></section>
"""

SECURITY_PAGE = """
<section class="plain"><div class="wrap">
  <p class="kicker">Security</p><h2>Report it privately.</h2>
  <p class="lead">Security problems go through the policy rather than a public issue, so there
    is a window to fix it before it is a headline.</p>
  <div class="grid g2" style="margin-top:36px">
    <div class="card"><h3>What is already true</h3><p>Values a sensitive field holds are redacted out of everything the model sees — including the text child of the field, which is where a secret was still being read from after the field itself had been cleared. Every token is compared in constant time with no early exit.</p></div>
    <div class="card"><h3>What it does not claim</h3><p>It does not bypass any site's security, and it ships no proxy network. Where a page asks for a human it hands the check over rather than pretending to be one.</p></div>
  </div>
</div></section>
"""


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    (OUT / "style.css").write_text(CSS, encoding="utf-8")
    made = []
    made.append(page("index.html", f"{BRAND} — the browser layer for AI agents",
                     "Describe a page once. Every look after that reports only what changed.",
                     INDEX, here="index.html"))
    made.append(simple("product.html", f"Product — {BRAND}",
                       "The engine, perception, actions, recording and the plugin architecture.",
                       "Product", "A browser layer, not an agent.",
                       "It perceives and acts. Your agent decides. That is the whole division, and it is enforced by a test.",
                       PRODUCT))
    made.append(simple("solutions.html", f"Solutions — {BRAND}",
                       "Research, forms, testing, authenticated work and data extraction.",
                       "Solutions", "What people run it for.",
                       "Five jobs, and the reason each one is cheaper here than it is elsewhere.",
                       SOLUTIONS))
    made.append(simple("showcase.html", f"Showcase — {BRAND}",
                       "The demo, the benchmarks, and what people run.",
                       "Showcase", "See it work.", "One command, and four sites measured against five rivals.",
                       SHOWCASE))
    made.append(simple("resources.html", f"Resources — {BRAND}",
                       "Documentation, deployment, changelog and security.",
                       "Resources", "The guides.", "Everything you need after the first command.",
                       RESOURCES))
    made.append(simple("pricing.html", f"Pricing — {BRAND}",
                       "Apache-2.0, self-hosted, and free.",
                       "Pricing", "Free. There is no second tier.",
                       "Apache-2.0, on your hardware, with no meter between you and it.",
                       PRICING))
    made.append(simple("company.html", f"Company — {BRAND}",
                       "One maintainer, in the open.",
                       "Company", "Built in the open.", "Pre-1.0, Apache-2.0, and honest about what is not done yet.",
                       COMPANY))
    made.append(simple("integrations.html", f"Integrations — {BRAND}",
                       "MCP server, CLI, Go SDK, WebMCP and webhooks.",
                       "Integrations", "Three doors, one engine.",
                       "MCP for an agent, the CLI for a shell, the SDK for a program. Nothing to sign up for.",
                       INTEGRATIONS))
    made.append(simple("license.html", f"License — {BRAND}",
                       "Apache-2.0, with no additions and no exceptions.",
                       "License", "Apache-2.0.", "Use it, fork it, ship it, sell what you build with it.",
                       LICENSE_PAGE))
    made.append(simple("contributing.html", f"Contributing — {BRAND}",
                       "How to send a patch, and the one house rule.",
                       "Contributing", "Send a patch.", "Issues and pull requests are welcome.",
                       CONTRIBUTING_PAGE))
    made.append(simple("security.html", f"Security — {BRAND}",
                       "Report a vulnerability privately.",
                       "Security", "Report it privately.", "Through the policy, not a public issue.",
                       SECURITY_PAGE))
    made.append(simple("comparisons.html", f"Comparisons — {BRAND}",
                       "Against Playwright MCP, Chrome DevTools MCP, browser-use and public-browser.",
                       "Comparisons", "Where we win, and where they do.",
                       "Measured in one sandbox, over each tool's own protocol, with no LLM involved.",
                       COMPARISONS))
    print("wrote style.css and", len(made), "pages:")
    for p in made:
        print("   docs/" + p)


if __name__ == "__main__":
    main()
