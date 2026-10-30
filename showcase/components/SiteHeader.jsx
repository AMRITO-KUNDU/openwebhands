const repositoryUrl = "https://github.com/AMRITO-KUNDU/openwebhands";

export default function SiteHeader() {
  return (
    <>
      <a className="skip-link" href="#top">Skip to content</a>
      <header className="site-header">
        <div className="wrap header-row">
          <a className="brand" href="#top" aria-label="OpenWebHands home">
            <img src="/assets/logo.svg" alt="" />
            <b>openwebhands</b>
          </a>
          <nav className="nav-links" aria-label="Main navigation">
            <a href="#how">How it fits</a>
            <a href="#why">Page changes</a>
            <a href="#capabilities">Capabilities</a>
            <a href="#connect">Connect</a>
            <a href="#proof">Evidence</a>
            <a href="#faq">FAQ</a>
          </nav>
          <div className="header-actions">
            <a className="header-github" href={repositoryUrl} target="_blank" rel="noreferrer">
              GitHub <span aria-hidden="true">↗</span>
            </a>
            <a className="button primary header-cta" href="#install">
              Get started <span className="arrow" aria-hidden="true">↗</span>
            </a>
          </div>
        </div>
      </header>
      <div className="top-note">
        <span className="note-tag">OPEN SOURCE</span>
        <span>Self-hosted · Your harness keeps the judgment · Apache-2.0</span>
        <a href={repositoryUrl} target="_blank" rel="noreferrer">Explore the source ↗</a>
      </div>
    </>
  );
}
