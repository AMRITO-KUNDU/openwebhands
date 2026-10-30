import Image from "next/image";
import { navigationLinks, projectLinks } from "../data/siteLinks";

export default function SiteHeader() {
  return (
    <>
      <a className="skip-link" href="#top">Skip to content</a>
      <header className="site-header">
        <div className="wrap header-row">
          <a className="brand" href="#top" aria-label="OpenWebHands home">
            <Image src="/assets/logo.svg" alt="" width={32} height={32} unoptimized />
            <b>openwebhands</b>
          </a>
          <nav className="nav-links" aria-label="Main navigation">
            {navigationLinks.map(({ id, label, href }) => (
              <a href={href} key={id}>{label}</a>
            ))}
          </nav>
          <div className="header-actions">
            <a className="header-github" href={projectLinks.repository} target="_blank" rel="noopener noreferrer">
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
        <a href={projectLinks.repository} target="_blank" rel="noopener noreferrer">Explore the source ↗</a>
      </div>
    </>
  );
}
