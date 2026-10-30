import { hero } from "../data/siteContent";

export default function HeroSection() {
  return (
    <section className="hero" aria-labelledby="hero-title">
      <div className="wrap hero-grid">
        <div className="hero-copy">
          <div className="eyebrow">{hero.eyebrow}</div>
          <h1 className="display" id="hero-title">
            <span className="headline-line">{hero.titleLead}</span>
            <span className="headline-line second-line">{hero.titleAccent}</span>
          </h1>
          <p className="lead">{hero.description}</p>
          <div className="hero-actions">
            <a className="button primary" href="#install">
              {hero.primaryAction} <span className="arrow" aria-hidden="true">↗</span>
            </a>
            <a className="button" href="#how">
              {hero.secondaryAction} <span className="arrow" aria-hidden="true">↓</span>
            </a>
          </div>
          <div className="hero-truth">
            <span className="dash" aria-hidden="true" />
            <span>{hero.boundary}</span>
          </div>
        </div>
        <div className="hero-visual">
          <span className="demo-label">ILLUSTRATIVE FLOW · NOT A LIVE SESSION</span>
          <figure
            className="visual-plate"
            role="group"
            aria-label="Illustration: OpenWebHands describes an account page, performs a requested click, then reports a changed page state."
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
              <strong id="hero-demo-caption">Observe → act → review the change</strong><span>CONCEPTUAL FLOW</span>
            </figcaption>
          </figure>
          <div className="side-note">
            <small>THE BOUNDARY</small>Your harness chooses the next action. OpenWebHands handles browser I/O.
          </div>
        </div>
      </div>
    </section>
  );
}
