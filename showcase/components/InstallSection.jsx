import { availability } from "../data/siteContent";
import { ArrowIcon } from "./Icon";

export default function InstallSection() {
  return (
    <section className="section install-section" id="availability" aria-labelledby="availability-title">
      <div className="wrap">
        <div className="section-head">
          <div className="eyebrow section-kicker">{availability.eyebrow}</div>
          <h2 id="availability-title">{availability.titleLead} <em>{availability.titleAccent}</em></h2>
          <p>{availability.description}</p>
        </div>
        <div className="availability-grid">
          {availability.cards.map((card) => (
            <article className="availability-card" key={card.id}>
              <span>{card.title}</span>
              <strong>{card.value}</strong>
            </article>
          ))}
        </div>
        <div className="availability-note">
          <p>{availability.note}</p>
          <a className="text-link" href="#connect">
            See the integration design <ArrowIcon size={14} />
          </a>
        </div>
      </div>
    </section>
  );
}
