import { flowStages } from "../data/siteContent";

export default function FlowSection() {
  return (
    <section className="section" id="how" aria-labelledby="flow-title">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">A browser layer, not another agent</div>
            <h2 id="flow-title">Your harness makes decisions.<br /><em>OpenWebHands handles browser I/O.</em></h2>
          </div>
          <p className="section-intro">
            The parts have clear owners. Keep your existing model, planner and policies; add a browser layer that runs where you choose.
          </p>
        </div>
        <div className="flow" role="list" aria-label="How OpenWebHands fits into an agent stack">
          {flowStages.map((item, index) => (
            <div className="flow-item" role="listitem" key={item.id}>
              <article className={`flow-card${item.focus ? " focus" : ""}`}>
                <div className="flow-top"><span>{item.label}</span><span className="flow-icon" aria-hidden="true">{item.icon}</span></div>
                <div><h3>{item.title}</h3><p>{item.description}</p></div>
              </article>
              {index < flowStages.length - 1 && <div className="flow-arrow" aria-hidden="true">→</div>}
            </div>
          ))}
        </div>
        <div className="boundary-note">
          <strong>No hidden planner.</strong> There is no built-in model, autonomous task runner or hosted browser account. Your harness decides what happens next.
        </div>
      </div>
    </section>
  );
}
