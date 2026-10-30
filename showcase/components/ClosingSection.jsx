import { closing } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";

export default function ClosingSection() {
  return (
    <section className="closing">
      <div className="wrap closing-row">
        <h2>{closing.titleLead}<br /><em>{closing.titleAccent}</em></h2>
        <p className="closing-description">Self-hosted browser I/O. The decision loop stays yours.</p>
        <div className="closing-actions">
          <a className="button primary" href={projectLinks.repository} target="_blank" rel="noopener noreferrer">
            {closing.primaryAction} <span className="arrow" aria-hidden="true">↗</span>
          </a>
          <a className="button" href="#install">{closing.secondaryAction} <span className="arrow" aria-hidden="true">↑</span></a>
        </div>
      </div>
    </section>
  );
}
