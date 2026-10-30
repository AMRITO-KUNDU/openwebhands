const repositoryUrl = "https://github.com/AMRITO-KUNDU/openwebhands";

export default function SiteHeader() {
  return (
    <>
      <div className="top-note">
        OPEN SOURCE <span>·</span> SELF-HOSTED <span>·</span> YOUR AGENT KEEPS THE JUDGMENT
      </div>
      <header className="site-header">
        <div className="wrap header-row">
          <a className="brand" href="#top" aria-label="OpenWebHands home">
            <img src="/assets/logo.svg" alt="" />
            <b>openwebhands</b>
          </a>
          <nav className="nav-links" aria-label="Main navigation">
            <a href="#why">Why this layer</a>
            <a href="#how">How it works</a>
            <a href="#connect">Connect</a>
            <a href="#proof">Evidence</a>
            <a href="#faq">FAQ</a>
          </nav>
          <a className="button primary header-cta" href={repositoryUrl} target="_blank" rel="noreferrer">
            View on GitHub <span className="arrow">↗</span>
          </a>
        </div>
      </header>
    </>
  );
}
