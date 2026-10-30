import { faqItems } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";

export default function FaqSection() {
  return (
    <section className="section" id="faq" aria-labelledby="faq-title">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">Clear answers before you wire it in</div>
            <h2 id="faq-title">Good questions.<br /><em>Plain answers.</em></h2>
          </div>
        </div>
        <div className="faq-list">
          {faqItems.map((item) => (
            <details key={item.id} open={item.initiallyOpen}>
              <summary>{item.question}</summary>
              <p>
                {item.answer}
                {item.link && (
                  <>
                    {" "}<a href={projectLinks[item.link.hrefKey]} target="_blank" rel="noopener noreferrer">{item.link.label}</a>
                    {item.afterLink || ""}
                  </>
                )}
              </p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}
