import { projectFacts } from "../data/siteContent";

export default function SignalStrip() {
  return (
    <section className="signal-strip frame" aria-labelledby="signal-title">
      <div className="wrap">
        <h2 id="signal-title">One browser layer. Your choice of interface.</h2>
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
