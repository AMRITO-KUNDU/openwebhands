"use client";

import { useState } from "react";
import CopyButton from "./CopyButton";
import { integrations } from "../data/integrations";

const tabIds = Object.keys(integrations);

export default function IntegrationsSection() {
  const [activeKey, setActiveKey] = useState("mcp");
  const active = integrations[activeKey];

  function handleTabKeyDown(event, currentIndex) {
    let nextIndex;
    if (event.key === "ArrowRight") nextIndex = (currentIndex + 1) % tabIds.length;
    else if (event.key === "ArrowLeft") nextIndex = (currentIndex - 1 + tabIds.length) % tabIds.length;
    else if (event.key === "Home") nextIndex = 0;
    else if (event.key === "End") nextIndex = tabIds.length - 1;
    else return;
    event.preventDefault();
    const nextKey = tabIds[nextIndex];
    setActiveKey(nextKey);
    document.getElementById(`tab-${nextKey}`)?.focus();
  }

  return (
    <section className="section ways-section" id="connect">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">One engine. Use it your way.</div>
            <h2>Meet your agent<br /><em>where it already runs.</em></h2>
          </div>
          <p className="section-intro">
            Choose the surface that fits your harness. The browser capability stays in the layer you operate.
          </p>
        </div>
        <div className="ways-grid">
          <div className="ways-copy">
            <div className="eyebrow section-kicker">Four entry points</div>
            <h3>MCP first?<br />There’s a CLI too.</h3>
            <p>Connect over MCP, drive a session from a shell, embed the Go interfaces, or use the lightweight Python client.</p>
            <div className="tool-count"><b>13</b> MCP tools by default <span aria-hidden="true">·</span> <b>39</b> with extended tools</div>
          </div>
          <div className="tool-content">
            <div className="tool-tabs" role="tablist" aria-label="OpenWebHands integration examples">
              {tabIds.map((key, index) => (
                <button
                  id={`tab-${key}`}
                  key={key}
                  type="button"
                  role="tab"
                  aria-selected={activeKey === key}
                  aria-controls="panel-code"
                  tabIndex={activeKey === key ? 0 : -1}
                  onClick={() => setActiveKey(key)}
                  onKeyDown={(event) => handleTabKeyDown(event, index)}
                >
                  {integrations[key].name}
                </button>
              ))}
            </div>
            <div className="code-panel" id="panel-code" role="tabpanel" aria-labelledby={`tab-${activeKey}`} tabIndex="0">
              <div className="code-top">
                <span>{active.label}</span>
                <CopyButton text={active.code} ariaLabel="Copy the displayed integration example" />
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
