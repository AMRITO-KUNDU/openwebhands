import { proof } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";

export default function ProofSection() {
  return (
    <section className="section proof" id="proof" aria-labelledby="proof-title">
      <div className="wrap proof-grid">
        <div className="proof-mark" role="group" aria-label={`${proof.value} of ${proof.value} scheduled runs passed`}>
          <div className="proof-number">{proof.value}<span>{proof.denominator}</span></div>
          <div className="proof-label">{proof.label}</div>
        </div>
        <div className="proof-copy">
          <div className="eyebrow section-kicker">{proof.eyebrow}</div>
          <h2 id="proof-title">{proof.titleLead}<br /><em>{proof.titleAccent}</em></h2>
          <p>{proof.description}</p>
          <div className="proof-badges" aria-label="Benchmark scope">
            {proof.scope.map((item) => <span key={item}>{item}</span>)}
          </div>
          <p className="proof-foot">{proof.caveat}</p>
          <a className="text-link" href={projectLinks.benchmark} target="_blank" rel="noopener noreferrer">
            Read methods and raw results <span aria-hidden="true">↗</span>
          </a>
        </div>
      </div>
    </section>
  );
}
