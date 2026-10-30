import { faqItems } from "../data/siteContent";

export default function FaqSection() {
  return (
    <section className="section" id="faq" aria-labelledby="faq-title">
      <div className="wrap faq-grid">
        <div className="faq-heading">
          <div className="eyebrow section-kicker">Availability and design</div>
          <h2 id="faq-title">Common <em>questions.</em></h2>
        </div>
        <div className="faq-list">
          {faqItems.map((item) => (
            <details key={item.id} open={item.initiallyOpen}>
              <summary>{item.question}</summary>
              <p>{item.answer}</p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}
