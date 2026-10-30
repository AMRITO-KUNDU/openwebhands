"use client";

import { useState } from "react";
import { projectLinks } from "../data/siteLinks";

const steps = [
  { id: "observe", title: "Read the page", description: "Get a page description in reading order, with roles, states, and available actions. Give your harness useful structure—not another wall of HTML.", command: "openwebhands look", label: "FIRST LOOK · PAGE DESCRIPTION" },
  { id: "act", title: "Request an action", description: "Target a control by its accessible name, in the page's original language. Ambiguous matches are refused rather than guessed.", command: 'openwebhands click --target "Continue"', label: "EXPLICIT ACTION · CHOSEN BY YOUR HARNESS" },
  { id: "review", title: "See what changed", description: "After the first look, later observations report page-state changes. Your harness reviews the update and chooses what happens next.", command: "openwebhands look", label: "NEXT LOOK · PAGE-STATE UPDATE" },
];

function BrowserDemo({ active }) {
  const changed = active === 2;
  return (
    <div className={`demo-scene scene-${steps[active].id}`} aria-hidden="true">
      <div className="demo-browser">
        <div className="demo-browser-bar"><span className="browser-dots"><i /><i /><i /></span><span>example.test / account</span><span>↗</span></div>
        <div className="demo-browser-body">
          <aside className="demo-sidebar"><span className="demo-app-mark">a</span><span className="sidebar-line active" /><span className="sidebar-line" /><span className="sidebar-line short" /></aside>
          <div className="demo-account">
            <span className="demo-breadcrumb">ACCOUNT / {changed ? "REVIEW" : "ACCESS"}</span>
            <h3>{changed ? "Confirm details" : "Account access"}</h3>
            <p>{changed ? "Review your account information." : "Continue to the next page."}</p>
            <div className="demo-field"><small>E-mail</small><span>alex@example.test</span></div>
            <div className="demo-field"><small>Workspace</small><span>My workspace</span></div>
            {changed ? <div className="demo-success"><span>✓</span> Page state updated</div> : <span className="demo-continue">Continue <span>→</span></span>}
          </div>
        </div>
      </div>
      {active === 1 && <div className="demo-cursor"><span className="cursor-shape" /><span className="cursor-caption">Continue</span></div>}
      <div className="observation-card">
        <div className="observation-heading"><i />{changed ? "What changed" : active === 1 ? "Requested action" : "Page description"}<span>OWH</span></div>
        {active === 1 ? (
          <div className="observation-lines"><span><b>action</b> click</span><span><b>target</b> &quot;Continue&quot;</span><span className="observation-note">The caller chooses the action.</span></div>
        ) : changed ? (
          <div className="observation-lines"><span className="delta-added">+ heading &quot;Confirm details&quot;</span><span className="delta-removed">− button &quot;Continue&quot;</span><span className="observation-note">Review before choosing the next step.</span></div>
        ) : (
          <div className="observation-lines"><span><b>heading</b> Account access</span><span><b>textbox</b> E-mail</span><span><b>button</b> Continue</span></div>
        )}
      </div>
    </div>
  );
}

export default function FlowSection() {
  const [active, setActive] = useState(0);
  function handleKeyDown(event, index) {
    let next;
    if (event.key === "ArrowDown" || event.key === "ArrowRight") next = (index + 1) % steps.length;
    else if (event.key === "ArrowUp" || event.key === "ArrowLeft") next = (index - 1 + steps.length) % steps.length;
    else if (event.key === "Home") next = 0;
    else if (event.key === "End") next = steps.length - 1;
    else return;
    event.preventDefault();
    setActive(next);
    document.getElementById(`demo-tab-${steps[next].id}`)?.focus();
  }
  return (
    <section className="section demo-section frame" id="how" aria-labelledby="flow-title">
      <div className="wrap">
        <div className="section-head"><h2 id="flow-title">See what a browser layer <em>can do.</em></h2><p>Read the page. Request an action. Review the change.</p></div>
        <div className="demo-layout">
          <div className="demo-tabs" role="tablist" aria-label="Browser interaction examples" aria-orientation="vertical">
            {steps.map((step, index) => (
              <button type="button" role="tab" id={`demo-tab-${step.id}`} aria-controls="browser-demo-panel" aria-selected={active === index} tabIndex={active === index ? 0 : -1} onClick={() => setActive(index)} onKeyDown={(event) => handleKeyDown(event, index)} key={step.id}>
                <span className="demo-tab-number">0{index + 1}</span><strong>{step.title}</strong><span className="demo-tab-description">{step.description}</span><span className="demo-tab-link">VIEW EXAMPLE <span aria-hidden="true">▸</span></span>
              </button>
            ))}
          </div>
          <div className="demo-panel" id="browser-demo-panel" role="tabpanel" aria-labelledby={`demo-tab-${steps[active].id}`} tabIndex={0}>
            <div className="demo-panel-label">ILLUSTRATIVE FLOW · NOT A LIVE SESSION</div>
            <BrowserDemo active={active} />
            <div className="demo-command"><span>{steps[active].label}</span><code><i aria-hidden="true">$</i> {steps[active].command}</code></div>
          </div>
        </div>
        <p className="demo-footnote">Your harness owns the decision loop. OpenWebHands provides browser I/O. <a href={projectLinks.harness} target="_blank" rel="noopener noreferrer">Read the harness guide <span aria-hidden="true">↗</span></a></p>
      </div>
    </section>
  );
}
