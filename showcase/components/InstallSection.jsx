import CopyButton from "./CopyButton";
import { install } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";

export default function InstallSection() {
  return (
    <section className="section install-section" id="install" aria-labelledby="install-title">
      <div className="wrap install-grid">
        <div className="install-copy">
          <div className="eyebrow section-kicker">{install.eyebrow}</div>
          <h2 id="install-title">{install.titleLead}<br /><em>{install.titleAccent}</em></h2>
          <p className="section-intro">{install.description}</p>
          <a className="text-link" href={projectLinks.deployment} target="_blank" rel="noopener noreferrer">
            See deployment and configuration choices <span aria-hidden="true">↗</span>
          </a>
        </div>
        <div className="install-box">
          <div className="code-top">
            <span>{install.commandLabel}</span>
            <CopyButton text={install.commands} label="COPY COMMANDS" ariaLabel="Copy the displayed install and startup commands" />
          </div>
          <pre><code>{install.commands}</code></pre>
          <div className="install-details">
            {install.details.map((detail) => (
              <div className="detail-chip" key={detail.id}><b>{detail.title}</b>{detail.text}</div>
            ))}
          </div>
          <p className="install-safe">{install.safetyNote}</p>
        </div>
      </div>
    </section>
  );
}
