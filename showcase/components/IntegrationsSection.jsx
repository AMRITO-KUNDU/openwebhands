"use client";

import { useState } from "react";
import CopyButton from "./CopyButton";
import { defaultIntegrationKey, integrations } from "../data/integrations";
import { projectLinks } from "../data/siteLinks";
import { ArrowIcon } from "./Icon";

const tabKeys = Object.keys(integrations);

export default function IntegrationsSection() {
  const [activeKey, setActiveKey] = useState(defaultIntegrationKey);
  const active = integrations[activeKey] ?? integrations[defaultIntegrationKey];

  function handleTabKeyDown(event, currentIndex) {
    let nextIndex;
    if (event.key === "ArrowRight") nextIndex = (currentIndex + 1) % tabKeys.length;
    else if (event.key === "ArrowLeft") nextIndex = (currentIndex - 1 + tabKeys.length) % tabKeys.length;
    else if (event.key === "Home") nextIndex = 0;
    else if (event.key === "End") nextIndex = tabKeys.length - 1;
    else return;

    event.preventDefault();
    const nextKey = tabKeys[nextIndex];
    setActiveKey(nextKey);
    document.getElementById(`integration-tab-${nextKey}`)?.focus();
  }

  return (
    <section className="section ways-section" id="connect" aria-labelledby="connect-title">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">One browser layer. Four interfaces.</div>
            <h2 id="connect-title">Connect through the interface <em>your stack already uses.</em></h2>
          </div>
          <p className="section-intro">Choose MCP, the CLI, Go, or Python. Your harness sends the action; OpenWebHands works with the browser you run.</p>
        </div>
        <div className="architecture" aria-label="Your harness sends actions to OpenWebHands, which controls Chrome or Chromium">
          <div className="architecture-node">
            <span className="architecture-label">Your harness</span>
            <strong>Model, policies, decisions</strong>
          </div>
          <ArrowIcon className="architecture-connector" />
          <div className="architecture-node focus">
            <span className="architecture-label">OpenWebHands</span>
            <strong>Self-hosted browser I/O</strong>
          </div>
          <ArrowIcon className="architecture-connector" />
          <div className="architecture-node">
            <span className="architecture-label">Chrome or Chromium</span>
            <strong>The browser you run</strong>
          </div>
        </div>
        <div className="ways-grid">
          <div className="ways-copy">
            <div className="eyebrow section-kicker">Pick your integration</div>
            <h3>One engine.<br />Choose your interface.</h3>
            <p>Use the entry point that fits your workflow. The agent loop stays with your harness.</p>
            <a className="text-link" href={projectLinks.api} target="_blank" rel="noopener noreferrer">
              Explore the API <ArrowIcon direction="external" size={14} />
            </a>
          </div>
          <div className="tool-content">
            <div className="tool-tabs" role="tablist" aria-label="OpenWebHands integration examples">
              {tabKeys.map((key, index) => (
                <button
                  id={`integration-tab-${key}`}
                  key={key}
                  type="button"
                  role="tab"
                  aria-selected={activeKey === key}
                  aria-controls="integration-panel"
                  tabIndex={activeKey === key ? 0 : -1}
                  onClick={() => setActiveKey(key)}
                  onKeyDown={(event) => handleTabKeyDown(event, index)}
                >
                  {integrations[key].name}
                </button>
              ))}
            </div>
            <div className="code-panel" id="integration-panel" role="tabpanel" aria-labelledby={`integration-tab-${activeKey}`} tabIndex={0}>
              <div className="code-top">
                <span>{active.label}</span>
                <CopyButton text={active.code} label="Copy" ariaLabel={`Copy the ${active.name} example`} />
              </div>
              <pre><code>{active.code}</code></pre>
              <p className="code-footnote">{active.note}</p>
              <a className="text-link integration-guide" href={active.guide.href} target="_blank" rel="noopener noreferrer">
                {active.guide.label} <ArrowIcon direction="external" size={14} />
              </a>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
