import { closing } from "../data/siteContent";
import { ArrowIcon } from "./Icon";

export default function ClosingSection() {
  return (
    <section className="closing">
      <div className="wrap closing-row">
        <h2>{closing.titleLead}<br /><em>{closing.titleAccent}</em></h2>
        <p className="closing-description">OpenWebHands is in development. The public release and verified setup guides are coming soon.</p>
        <div className="closing-actions">
          <span className="status-badge" role="status">{closing.primaryAction}</span>
          <a className="button" href="#connect">
            {closing.secondaryAction} <ArrowIcon />
          </a>
        </div>
      </div>
    </section>
  );
}
