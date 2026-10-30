import { ArrowIcon } from "./Icon";

export default function IntegrationsSection() {
  return (
    <section className="section ways-section" id="connect" aria-labelledby="connect-title">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">One browser layer. Flexible interfaces.</div>
            <h2 id="connect-title">Keep the stack <em>you already use.</em></h2>
          </div>
          <p className="section-intro">The integration design keeps the browser layer separate from your harness. Client-specific setup will follow only after the release paths are tested.</p>
        </div>
        <p className="integration-disclaimer" role="note">Coming soon. The diagram and status cards describe development direction only; they are not public installation instructions. No client setup guide or release date has been announced.</p>
        <div className="architecture" aria-label="Your harness connects through OpenWebHands to Chrome or Chromium">
          <div className="architecture-node">
            <span className="architecture-label">Your harness</span>
            <strong>Model, policies, decisions</strong>
          </div>
          <ArrowIcon className="architecture-connector" />
          <div className="architecture-node focus">
            <span className="architecture-label">OpenWebHands</span>
            <strong>Self-hosted browser I/O</strong>
          </div>
          <ArrowIcon className="architecture-connector" />
          <div className="architecture-node">
            <span className="architecture-label">Chrome or Chromium</span>
            <strong>The browser you run</strong>
          </div>
        </div>
        <div className="ways-grid">
          <div className="ways-copy">
            <div className="eyebrow section-kicker">Integration status</div>
            <h3>One engine.<br />No client lock-in.</h3>
            <p>MCP is the planned common boundary. The model, policies, and decision loop stay in the harness you already operate.</p>
            <a className="text-link" href="#availability">
              See project status <ArrowIcon size={14} />
            </a>
          </div>
          <div className="availability-grid integration-status-grid" aria-label="Planned integration status">
            <article className="availability-card">
              <span>Common interface</span>
              <strong>MCP-first · guide coming soon</strong>
            </article>
            <article className="availability-card">
              <span>OpenClaw + Claude Code</span>
              <strong>Guides planned · not verified</strong>
            </article>
            <article className="availability-card">
              <span>CLI · Go SDK · Python</span>
              <strong>Pre-release source only</strong>
            </article>
          </div>
        </div>
      </div>
    </section>
  );
}
