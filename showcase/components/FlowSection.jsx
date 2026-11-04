"use client";

import { useEffect, useState } from "react";
import { ArrowIcon } from "./Icon";

const steps = [
  { id: "observe", title: "Observe the page", description: "Get a structured description with accessible names, roles, and states.", command: "openwebhands look", label: "FIRST LOOK · PAGE DESCRIPTION" },
  { id: "act", title: "Request an action", description: "Your harness selects the action and target. Ambiguous matches are not guessed.", command: 'openwebhands click --target "Continue"', label: "EXPLICIT ACTION · CHOSEN BY YOUR HARNESS" },
  { id: "review", title: "Review the change", description: "See the page-state update; your harness decides what happens next.", command: "openwebhands look", label: "NEXT LOOK · PAGE-STATE UPDATE" },
];

function BrowserDemo({ active }) {
  const changed = active === 2;
  return (
    <div className={`demo-scene scene-${steps[active].id}`} key={steps[active].id} aria-hidden="true">
      <div className="demo-browser">
        <div className="demo-browser-bar"><span className="browser-dots"><i /><i /><i /></span><span>example.test / account</span><ArrowIcon direction="external" size={13} /></div>
        <div className="demo-browser-body">
          <aside className="demo-sidebar"><span className="demo-app-mark">a</span><span className="sidebar-line active" /><span className="sidebar-line" /><span className="sidebar-line short" /></aside>
          <div className="demo-account">
            <span className="demo-breadcrumb">ACCOUNT / {changed ? "REVIEW" : "ACCESS"}</span>
            <h3>{changed ? "Confirm details" : "Account access"}</h3>
            <p>{changed ? "Review your account information." : "Continue to the next page."}</p>
            <div className="demo-field"><small>E-mail</small><span>alex@example.test</span></div>
            <div className="demo-field"><small>Workspace</small><span>My workspace</span></div>
            {changed ? <div className="demo-success"><span>✓</span> Page state updated</div> : <span className="demo-continue">Continue <ArrowIcon size={12} /></span>}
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
  const [autoAdvanceEnabled, setAutoAdvanceEnabled] = useState(null);
  const [isHovering, setIsHovering] = useState(false);
  const [hasFocus, setHasFocus] = useState(false);

  useEffect(() => {
    const preference = window.matchMedia("(prefers-reduced-motion: reduce)");
    const syncPreference = () => setAutoAdvanceEnabled(!preference.matches);
    syncPreference();
    preference.addEventListener("change", syncPreference);
    return () => preference.removeEventListener("change", syncPreference);
  }, []);

  useEffect(() => {
    if (!autoAdvanceEnabled || isHovering || hasFocus) return undefined;
    const interval = window.setInterval(() => {
      if (document.visibilityState === "visible") {
        setActive((current) => (current + 1) % steps.length);
      }
    }, 5000);
    return () => window.clearInterval(interval);
  }, [autoAdvanceEnabled, isHovering, hasFocus]);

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

  const rotationMessage = autoAdvanceEnabled === null
    ? "THREE-STEP BROWSER FLOW"
    : autoAdvanceEnabled
      ? "AUTO-ADVANCES EVERY 5 SECONDS · PAUSES WHILE YOU EXPLORE"
      : "AUTO-ADVANCE OFF · REDUCED-MOTION PREFERENCE";

  return (
    <section className="section demo-section frame" id="how" aria-labelledby="flow-title">
      <div className="wrap">
        <div className="section-head"><h2 id="flow-title">Observe. Act. <em>Review.</em></h2><p>A clear browser workflow, with the next decision left to your harness.</p><p className="demo-rotation" aria-hidden="true">{rotationMessage}</p></div>
        <div
          className="demo-layout"
          onMouseEnter={() => setIsHovering(true)}
          onMouseLeave={() => setIsHovering(false)}
          onFocusCapture={() => setHasFocus(true)}
          onBlurCapture={(event) => {
            if (!event.currentTarget.contains(event.relatedTarget)) setHasFocus(false);
          }}
        >
          <div className="demo-tabs" role="tablist" aria-label="Browser interaction examples" aria-orientation="vertical">
            {steps.map((step, index) => (
              <button type="button" role="tab" id={`demo-tab-${step.id}`} aria-controls="browser-demo-panel" aria-selected={active === index} tabIndex={active === index ? 0 : -1} onClick={() => setActive(index)} onKeyDown={(event) => handleKeyDown(event, index)} key={step.id}>
                <span className="demo-tab-number">0{index + 1}</span><strong>{step.title}</strong><span className="demo-tab-description">{step.description}</span><span className="demo-tab-link">View example <ArrowIcon size={13} /></span>
              </button>
            ))}
          </div>
          <div className="demo-panel" id="browser-demo-panel" role="tabpanel" aria-labelledby={`demo-tab-${steps[active].id}`} tabIndex={0}>
            <div className="demo-panel-label">ILLUSTRATIVE FLOW · NOT A LIVE SESSION</div>
            <BrowserDemo active={active} />
            <div className="demo-command"><span>{steps[active].label}</span><code><i aria-hidden="true">$</i> {steps[active].command}</code></div>
          </div>
        </div>
        <p className="demo-footnote">Your harness decides what happens next. Public client integration guides are coming soon.</p>
      </div>
    </section>
  );
}
