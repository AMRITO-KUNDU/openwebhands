import { deltaContent } from "../data/siteContent";

export default function DeltaSection() {
  return (
    <section className="section delta-section" id="why" aria-labelledby="delta-title">
      <div className="wrap delta-columns">
        <div className="delta-left">
          <div className="eyebrow section-kicker">{deltaContent.eyebrow}</div>
          <h2 id="delta-title">{deltaContent.titleLead}<br /><em>{deltaContent.titleAccent}</em></h2>
          <p>{deltaContent.description}</p>
          <div className="delta-quote"><i aria-hidden="true">↳</i><span>{deltaContent.note}</span></div>
        </div>
        <div className="delta-card" role="group" aria-labelledby="delta-card-title">
          <div className="delta-card-top"><span id="delta-card-title">OBSERVATION FLOW</span><span className="live-dot">PAGE STATE</span></div>
          {deltaContent.steps.map((step) => (
            <div className="step-row" key={step.id}>
              <span className="step-num">{step.number}</span>
              <div><h3>{step.title}</h3><p>{step.description}</p></div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
