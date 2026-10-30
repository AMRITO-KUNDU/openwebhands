import CopyButton from "./CopyButton";
import { install } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";

const setupSteps = [
  {
    number: "01",
    title: "Install the CLI",
    description: "Install the binary on infrastructure you manage, then initialize its private configuration.",
    art: "terminal",
  },
  {
    number: "02",
    title: "Keep config private",
    description: "Initialization writes a private config and generates the bearer token used to protect HTTP MCP.",
    art: "config",
  },
  {
    number: "03",
    title: "Connect your harness",
    description: "Choose MCP, CLI, Go or the Python client and point it at the Chrome or Chromium browser you run.",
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
        <p className="setup-note">Illustrations are conceptual; use the exact commands and requirements below.</p>
        <div className="install-grid">
          <div className="install-copy">
            <div className="eyebrow section-kicker">{install.eyebrow}</div>
            <h3>Install locally.<br />Connect your harness.</h3>
            <p className="section-intro">Chrome or Chromium must be available on the machine running OpenWebHands. The browser layer does not use a model-provider API key.</p>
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
      </div>
    </section>
  );
}
