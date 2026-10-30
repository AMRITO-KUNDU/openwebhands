import { closing } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";
import { ArrowIcon } from "./Icon";

export default function ClosingSection() {
  return (
    <section className="closing">
      <div className="wrap closing-row">
        <h2>{closing.titleLead}<br /><em>{closing.titleAccent}</em></h2>
        <p className="closing-description">Self-hosted browser access for the agent system you already run.</p>
        <div className="closing-actions">
          <a className="button primary" href={projectLinks.repository} target="_blank" rel="noopener noreferrer">
            {closing.primaryAction} <ArrowIcon direction="external" />
          </a>
          <a className="button" href={projectLinks.quickstart} target="_blank" rel="noopener noreferrer">
            {closing.secondaryAction} <ArrowIcon direction="external" />
          </a>
        </div>
      </div>
    </section>
  );
}
