import CopyButton from "./CopyButton";
import { install } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";
import { ArrowIcon } from "./Icon";

const setupSteps = [
  {
    number: "01",
    title: "Install OpenWebHands",
    description: "Install the binary in the environment where the browser will run.",
    art: "terminal",
  },
  {
    number: "02",
    title: "Initialize configuration",
    description: "Create a private config and generate a token for HTTP MCP.",
    art: "config",
  },
  {
    number: "03",
    title: "Connect your harness",
    description: "Choose MCP, the CLI, Go, or Python and use your Chrome or Chromium browser.",
    art: "browser",
  },
];

function SetupIllustration({ type }) {
  if (type === "terminal") {
    return (
      <div className="setup-art setup-terminal" aria-hidden="true">
        <span className="setup-terminal-bar"><i /><i /><i /></span>
        <span><b>$</b> openwebhands init</span>
        <span><b>$</b> openwebhands start</span>
      </div>
    );
  }

  if (type === "config") {
    return (
      <div className="setup-art setup-config" aria-hidden="true">
        <span className="setup-config-title">config.yaml</span>
        <span><i /> http:</span>
        <span className="setup-config-indent"><i /> bearer_token: ••••••••</span>
        <span className="setup-config-indent"><i /> bind: 127.0.0.1</span>
      </div>
    );
  }

  return (
    <div className="setup-art setup-browser" aria-hidden="true">
      <span className="setup-browser-bar"><i /> chrome / chromium</span>
      <span className="setup-browser-window"><i /><i /><i /></span>
      <span className="setup-browser-link">harness ↔ browser I/O</span>
    </div>
  );
}

export default function InstallSection() {
  return (
    <section className="section install-section" id="install" aria-labelledby="install-title">
      <div className="wrap">
        <div className="section-head">
          <h2 id="install-title">{install.titleLead} <em>{install.titleAccent}</em></h2>
          <p>{install.description}</p>
        </div>
        <div className="setup-grid">
          {setupSteps.map((step) => (
            <article className="setup-card" key={step.number}>
              <SetupIllustration type={step.art} />
              <span className="setup-number">{step.number}</span>
              <h3>{step.title}</h3>
              <p>{step.description}</p>
            </article>
          ))}
        </div>
        <div className="install-grid">
          <div className="install-copy">
            <div className="eyebrow section-kicker">{install.eyebrow}</div>
            <h3>Install locally.<br />Connect your harness.</h3>
            <p className="section-intro">Chrome or Chromium must be available on the machine running OpenWebHands.</p>
            <div className="install-resources">
              <a className="text-link" href={projectLinks.installation} target="_blank" rel="noopener noreferrer">
                Read installation instructions <ArrowIcon direction="external" size={14} />
              </a>
              <a className="text-link" href={projectLinks.deployment} target="_blank" rel="noopener noreferrer">
                Review deployment options <ArrowIcon direction="external" size={14} />
              </a>
            </div>
          </div>
          <div className="install-box">
            <div className="code-top">
              <span>{install.commandLabel}</span>
              <CopyButton text={install.commands} label="Copy commands" ariaLabel="Copy the displayed install and startup commands" />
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
      </div>
    </section>
  );
}
