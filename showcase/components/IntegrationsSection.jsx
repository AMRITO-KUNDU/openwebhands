"use client";

import { useState } from "react";
import CopyButton from "./CopyButton";
import { defaultIntegrationKey, integrations } from "../data/integrations";
import { projectLinks } from "../data/siteLinks";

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
            <div className="eyebrow section-kicker">One engine. Choose your interface.</div>
            <h2 id="connect-title">One browser engine.<br /><em>Four ways to connect.</em></h2>
          </div>
          <p className="section-intro">
            Use MCP, the CLI, Go interfaces or the lightweight Python client. The browser capability stays in the layer you operate.
          </p>
        </div>
        <div className="architecture" aria-label="Your harness chooses actions, OpenWebHands handles browser I/O, and Chrome or Chromium is the real browser">
          <div className="architecture-node">
            <span className="architecture-label">Your harness</span>
            <strong>Model, planner, policies</strong>
          </div>
          <span className="architecture-connector" aria-hidden="true">→</span>
          <div className="architecture-node focus">
            <span className="architecture-label">OpenWebHands</span>
            <strong>Self-hosted browser I/O</strong>
          </div>
          <span className="architecture-connector" aria-hidden="true">→</span>
          <div className="architecture-node">
            <span className="architecture-label">Chrome or Chromium</span>
            <strong>Your real browser</strong>
          </div>
        </div>
        <div className="ways-grid">
          <div className="ways-copy">
            <div className="eyebrow section-kicker">Four ways to connect</div>
            <h3>One browser layer.<br />Your choice of interface.</h3>
            <p>Pick the entry point that fits your stack. OpenWebHands returns browser results to your caller; it does not take over the agent&apos;s decision loop.</p>
            <a className="text-link" href={projectLinks.api} target="_blank" rel="noopener noreferrer">
              See the current MCP tool catalog <span aria-hidden="true">↗</span>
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
                <CopyButton text={active.code} ariaLabel={`Copy the ${active.name} example`} />
              </div>
              <pre><code>{active.code}</code></pre>
              <p className="code-footnote">{active.note}</p>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
