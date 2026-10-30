const repositoryUrl = "https://github.com/AMRITO-KUNDU/openwebhands";

export default function HeroSection() {
  return (
    <section className="hero">
      <div className="wrap hero-grid">
        <div className="hero-copy">
          <div className="eyebrow">A browser layer for external agents</div>
          <h1 className="display">
            Your agent has the plan.<br />
            <span className="second-line">Give it a browser.</span>
          </h1>
          <p className="lead">
            OpenWebHands gives the agent you already run a real Chrome or Chromium browser—self-hosted,
            under your control, and ready over MCP, CLI, Go, or Python.
          </p>
          <div className="hero-actions">
            <a className="button primary" href="#install">
              Get started <span className="arrow">↘</span>
            </a>
            <a className="button" href={repositoryUrl} target="_blank" rel="noreferrer">
              Explore the source <span className="arrow">↗</span>
            </a>
          </div>
          <div className="hero-truth">
            <span className="dash" />
            <span>Not another agent. Not a hosted browser service.</span>
          </div>
        </div>
        <div className="hero-visual">
          <span className="demo-label">ILLUSTRATIVE UI · NOT A LIVE SESSION</span>
          <figure
            className="visual-plate"
            aria-label="Conceptual illustration of a page description, an action by accessible name, and a resulting state update."
          >
            <div className="window-chrome">
              <span className="window-dots" aria-hidden="true"><i /><i /><i /></span>
              <span>example.test / account</span>
              <span>CHROMIUM</span>
            </div>
            <div className="visual-grid">
              <div className="window-state">
                <div className="state-overline"><span>First look</span><span>Page description</span></div>
                <div className="state-line"><span>heading</span><b>Account access</b></div>
                <div className="state-line"><span>button</span><b>Continue</b></div>
              </div>
              <div className="visual-arrow" aria-hidden="true">→</div>
              <div className="window-state changed">
                <div className="state-overline"><span>Next look</span><span>State update</span></div>
                <div className="state-line"><span className="plus">+</span><b>Page changed</b></div>
                <div className="state-line"><span>heading</span><b>Confirm details</b></div>
              </div>
            </div>
            <div className="visual-action">
              <span>EXAMPLE CLI ACTION</span>openwebhands click --target "Continue"
            </div>
            <figcaption className="visual-caption">
              <strong>Page → action → what changed</strong><span>CONCEPTUAL FLOW</span>
            </figcaption>
          </figure>
          <div className="side-note">
            <small>THE BOUNDARY</small>Your agent decides what to do next. OpenWebHands handles browser I/O.
          </div>
        </div>
      </div>
    </section>
  );
}
