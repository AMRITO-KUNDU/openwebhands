const steps = [
  ["01", "Look at the page", "Receive a page description in reading order, with roles and states."],
  ["02", "Take an action", "Target an element by the accessible name a person can see."],
  ["03", "Look again", "Get the state update; the next decision stays with your harness."],
];

export default function DeltaSection() {
  return (
    <section className="section delta-section" id="why">
      <div className="wrap delta-columns">
        <div className="delta-left">
          <div className="eyebrow section-kicker">A smaller view can be a better view</div>
          <h2>Don’t reread the page.<br /><em>See what changed.</em></h2>
          <p>
            The first observation describes the page. Later observations return page-state changes—so your
            harness can focus on what is new after an action, not repeat an unchanged description.
          </p>
          <div className="delta-quote"><i>↳</i><span>Less page repetition.<br />More room for the agent’s actual work.</span></div>
        </div>
        <div className="delta-card" aria-label="Illustration of the observation flow">
          <div className="delta-card-top"><span>OBSERVATION FLOW</span><span className="live-dot">PAGE STATE</span></div>
          {steps.map(([number, title, description]) => (
            <div className="step-row" key={number}>
              <span className="step-num">{number}</span>
              <div><h3>{title}</h3><p>{description}</p></div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
