import { Link } from "react-router-dom";
import { Section, Kicker, Lead, Grid, Card, Buttons, Install, BenchTable } from "../components/Bits.jsx";
import { BRAND, SITES, RIVALS, BENCH } from "../content.js";

export default function Home() {
  return (
    <>
      <header>
        <div className="wrap">
          <h1>Your agent reads<br />the page. <span className="hl">Once.</span></h1>
          <p className="sub">Every browser tool re-sends the whole page on every step.
            {" "}{BRAND} describes it once, then reports only what changed — so context stops
            growing with the square of the steps.</p>
          <Buttons>
            <Link className="btn primary" to="/#install">Start for free</Link>
            <Link className="btn outline" to="/showcase">See the benchmarks</Link>
          </Buttons>
          <p className="tiny" style={{ marginTop: 18 }}>Apache-2.0 · one binary · no runtime · no cloud account · no API key</p>
        </div>
      </header>

      <div className="wrap">
        <div className="shot"><img src="/demo.gif" alt="The demo: open a page, describe it, describe it again for 605 characters" /></div>
        <p className="tiny" style={{ textAlign: "center", marginTop: 14 }}>
          The whole idea in one command. <code>openwebhands demo</code>.
        </p>
      </div>

      <div className="wrap">
        <div className="names">
          <span>Works with</span><span>Claude Code</span><span>Codex</span><span>Cursor</span>
          <span>Hermes</span><span>MCP</span><span>CLI</span><span>Go SDK</span>
        </div>
      </div>

      <Section id="why">
        <Kicker>The one idea</Kicker>
        <h2 style={{ marginBottom: 34 }}>The page is paid for once, not once per step.</h2>
        <div className="shot" style={{ marginBottom: 44 }}>
          <img src="/benchmark.svg" alt={`${BRAND} against four rivals: payload per look on four sites`} />
        </div>
        <div className="split">
          <div className="txt">
            <Kicker>In practice</Kicker>
            <h2>36,853 characters, then 605.</h2>
            <Lead>A second look at <code>github.com/torvalds/linux</code> costs
              <strong> 605 characters instead of 36,853</strong> — 61× smaller, because nothing
              had changed. That is the whole product, and it is measured rather than asserted.</Lead>
          </div>
          <div className="stats">
            <div className="stat"><b>61×</b><small>smaller on a second look, unchanged page</small></div>
            <div className="stat"><b>45.9×</b><small>smaller than Playwright MCP on Wikipedia</small></div>
            <div className="stat"><b>13</b><small>tools in the default MCP surface</small></div>
            <div className="stat"><b>0</b><small>secrets in the payload, on a page with a card field</small></div>
          </div>
        </div>
      </Section>

      <Section>
        <div className="split rev">
          <div className="txt">
            <Kicker>Perception</Kicker>
            <h2>See what your agent can act on.</h2>
            <Lead>The page in reading order: what each element is, its state, and what it will do —
              in words rather than syntax. Compact mode returns only the things you can act on,
              one line each.</Lead>
          </div>
          <div className="shot"><img src="/demo.gif" alt="A page described as structure" /></div>
        </div>
      </Section>

      <Section>
        <Kicker>Actions</Kicker>
        <h2>Every action a real page needs.</h2>
        <Lead>Act on elements by name, not by pixels — so a redesign does not break the flow.</Lead>
        <Grid cols={3}>
          <Card n="01" title="Click by name"><code>click "Sign in"</code>. No ref to carry between calls, and an ambiguous name is refused rather than guessed.</Card>
          <Card n="02" title="Fill and submit">Forms, file uploads, downloads, keyboard chords, and a form that only submits on a keystroke.</Card>
          <Card n="03" title="Hover, drag, scroll">A menu that opens on hover, a slider you drag, the part of the page below the fold.</Card>
          <Card n="04" title="Read and see">The readable text, or an annotated PNG with every actionable element boxed and labelled.</Card>
          <Card n="05" title="Clear challenges">A Cloudflare interstitial, or a reCAPTCHA / hCaptcha / Turnstile checkbox — no solver account needed.</Card>
          <Card n="06" title="Hand off to a person">When something needs a human it asks, with a live crop of the QR or code field, rather than pretending.</Card>
        </Grid>
      </Section>

      <Section>
        <Kicker>Use cases</Kicker>
        <h2>Anything you can do in a browser, your agent can too.</h2>
        <Lead>Eight jobs, and the reason each one is cheaper here than it is elsewhere.</Lead>
        <Grid cols={3}>
          <Card title="Multi-page research" to="/solutions#research">A research agent visits the same page twice more often than anyone admits. The second visit costs the difference.</Card>
          <Card title="Forms and checkout" to="/solutions#forms">Every field addressed by its visible name, and a step that fails naming the step rather than the batch.</Card>
          <Card title="Catch broken flows" to="/solutions#testing">Console errors, failed requests and dialogs surfaced rather than left for the agent to notice.</Card>
          <Card title="Behind a login" to="/solutions#auth">Values a field holds are redacted out of everything the model sees — including the text child of the field.</Card>
          <Card title="Data extraction" to="/solutions#data">The readable content a person would take away, or every node as an object with its role, name, state and depth.</Card>
          <Card title="Unblock a stuck agent" to="/product#actions">When a step needs a person it asks, with a live crop of the QR or code field, rather than pretending.</Card>
          <Card title="Run it unattended" to="/product#recording">Recording to MP4, signed webhooks, and an SSE stream, so a run nobody watched is still a run you can read.</Card>
          <Card title="Keep the data at home" to="/pricing">No account, no telemetry, nothing reaching out. It works air-gapped, and the cookies never leave your machine.</Card>
        </Grid>
        <Buttons left>
          <Link className="btn primary" to="/#install">Start for free</Link>
          <Link className="btn outline" to="/showcase">See the benchmarks</Link>
        </Buttons>
      </Section>

      <div className="band">
        <div className="wrap">
          <h2>Zero setup. Real results.</h2>
          <p>One binary, a Chrome, and a command. No account, no cloud, nothing reaching out.</p>
          <div className="cta" style={{ marginTop: 26 }}>
            <Link className="btn" style={{ background: "#fff", color: "var(--accent)" }} to="/#install">Start for free</Link>
            <Link className="btn outline" style={{ borderColor: "rgba(255,255,255,.5)", color: "#fff" }} to="/product">How it works</Link>
          </div>
        </div>
      </div>

      <Section id="benchmarks">
        <Kicker>Benchmarks</Kicker>
        <h2>Four sites, five rivals, one browser.</h2>
        <Lead>Each tool was driven over its own protocol on the same Chrome at the same viewport.
          None of them needed an LLM — a page description is made by the browser layer, and that
          is the layer under test.</Lead>
        <BenchTable SITES={SITES} RIVALS={RIVALS} BENCH={BENCH} />
        <p className="tiny" style={{ marginTop: 18 }}>Payload per look, in characters. Lower is
          better. One sample per site; live pages move. Every server got one warm-up navigation
          before measuring.</p>
      </Section>

      <Section id="install">
        <div className="split">
          <div className="txt">
            <Kicker>Install</Kicker>
            <h2>One command. No toolchain.</h2>
            <Lead>Downloads the prebuilt binary, verifies the published checksum, and stops if it
              does not match. It needs Chrome or Chromium on the machine, and that is the whole
              dependency list.</Lead>
            <Buttons left>
              <Link className="btn primary" to="/resources#deploy">Deploy it</Link>
              <a className="btn outline" href="https://github.com/AMRITO-KUNDU/openwebhands">Read the source</a>
            </Buttons>
          </div>
          <div><Install /></div>
        </div>
      </Section>

      <Section id="docs">
        <Kicker>Documentation</Kicker>
        <h2>Everything, on one page each.</h2>
        <Grid cols={3}>
          <Card title="Product" to="/product" cta="Read it">The engine, perception, actions, recording, and the plugin architecture.</Card>
          <Card title="Solutions" to="/solutions" cta="Read it">Research, forms and checkout, testing, authenticated work, data extraction.</Card>
          <Card title="Integrations" to="/integrations" cta="Read it">MCP server, CLI, Go SDK, WebMCP, and webhooks.</Card>
          <Card title="Comparisons" to="/comparisons" cta="Read it">Against Playwright MCP, Chrome DevTools MCP, browser-use and public-browser.</Card>
          <Card title="Resources" to="/resources" cta="Read it">Guides, deployment, the changelog, and the security policy.</Card>
          <Card title="Showcase" to="/showcase" cta="Read it">The demo, the benchmarks, and what people run.</Card>
        </Grid>
      </Section>
    </>
  );
}
