export default function HeroSection() {
  return (
    <section className="hero" aria-labelledby="hero-title">
      <div className="wrap hero-grid">
        <div className="hero-copy">
          <div className="eyebrow">Self-hosted browser I/O for agent harnesses</div>
          <h1 className="display" id="hero-title">
            Your agent has the plan.<br />
            <span className="second-line">Give it a browser.</span>
          </h1>
          <p className="lead">
            Connect the agent and control loop you already run to real Chrome or Chromium on infrastructure you manage.
            OpenWebHands handles browser I/O; your harness decides what happens next.
          </p>
          <div className="hero-actions">
            <a className="button primary" href="#install">
              Install the binary <span className="arrow" aria-hidden="true">↗</span>
            </a>
            <a className="button" href="#connect">
              Choose an interface <span className="arrow" aria-hidden="true">↓</span>
            </a>
          </div>
          <div className="hero-truth">
            <span className="dash" aria-hidden="true" />
            <span>No built-in model. No hosted browser account.</span>
          </div>
        </div>
        <div className="hero-visual">
          <span className="demo-label">ILLUSTRATIVE FLOW · NOT A LIVE SESSION</span>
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
            <small>THE BOUNDARY</small>Your agent chooses the next action. OpenWebHands handles browser I/O.
          </div>
        </div>
      </div>
    </section>
  );
}
