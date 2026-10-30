import { capabilityCards } from "../data/siteContent";

export default function CapabilitiesSection() {
  return (
    <section className="section" id="capabilities" aria-labelledby="capabilities-title">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">Browser work, with useful edges</div>
            <h2 id="capabilities-title">Observe a page.<br /><em>Act, then review.</em></h2>
          </div>
          <p className="section-intro">
            Browser interaction is the core. Supporting tools help a real session work with pages, files and human handoffs.
          </p>
        </div>
        <div className="capabilities">
          {capabilityCards.map((item) => (
            <article className="cap-card" key={item.id}>
              <span className="cap-index">{item.index}</span>
              <span className="little-mark" aria-hidden="true" />
              <h3>{item.title}</h3>
              <p>{item.description}</p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
