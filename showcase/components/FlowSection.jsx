import { Fragment } from "react";

const flow = [
  {
    label: "01 / CALLER-OWNED",
    icon: "◎",
    title: "Your agent & policies",
    description: "Bring the model, planner, credentials and rules you already trust.",
  },
  {
    label: "02 / SELF-HOSTED",
    icon: "◉",
    title: "OpenWebHands",
    description: "Describe pages, resolve browser actions and return results to the caller.",
    focus: true,
  },
  {
    label: "03 / REAL BROWSER",
    icon: "▣",
    title: "Chrome or Chromium",
    description: "The browser runs on the machine or deployment you configure.",
  },
];

export default function FlowSection() {
  return (
    <section className="section" id="how">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">A deliberately clear boundary</div>
            <h2>The browser does the work.<br /><em>Your agent does the thinking.</em></h2>
          </div>
          <p className="section-intro">
            Three parts, one owner for each job. OpenWebHands adds browser I/O to your stack without
            taking over its control loop.
          </p>
        </div>
        <div className="flow" aria-label="How OpenWebHands fits into an agent stack">
          {flow.map((item, index) => (
            <Fragment key={item.label}>
              <article className={`flow-card${item.focus ? " focus" : ""}`}>
                <div className="flow-top"><span>{item.label}</span><span className="flow-icon">{item.icon}</span></div>
                <div><h3>{item.title}</h3><p>{item.description}</p></div>
              </article>
              {index < flow.length - 1 && <div className="flow-arrow" aria-hidden="true">→</div>}
            </Fragment>
          ))}
        </div>
        <div className="boundary-note">
          <strong>No hidden planner.</strong> There is no built-in model, goal planner, autonomous task
          runner or hosted browser account. OpenWebHands is the browser layer; your harness chooses what
          happens next.
        </div>
      </div>
    </section>
  );
}
