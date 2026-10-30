import { projectFacts } from "../data/siteContent";

export default function SignalStrip() {
  return (
    <section className="signal-strip" aria-label="OpenWebHands at a glance">
      <div className="wrap">
        <ul className="signal-grid">
          {projectFacts.map((fact) => (
            <li className="signal" key={fact.id}>
              <strong>{fact.label}</strong>
              <span>{fact.value}</span>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}
