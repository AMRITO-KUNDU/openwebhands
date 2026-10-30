const capabilities = [
  ["01 / PERCEIVE", "Read the page in order", "Get page descriptions with element roles, states and actions in plain language."],
  ["02 / TARGET", "Act by accessible name", "Use visible names in their original language. Ambiguous matches are refused rather than guessed."],
  ["03 / UPDATE", "Return what changed", "Later observations report page-state changes since the prior look."],
  ["04 / INTERACT", "Work with the real page", "Scroll, hover, drag, type, press keys and interact with forms."],
  ["05 / CONNECT", "Work with page tools", "Handle uploads, downloads, readable page text and WebMCP tools a site exposes."],
  ["06 / OBSERVE", "Keep a human in the loop", "Session recording, live view and handoff support help when a person is needed."],
];

export default function CapabilitiesSection() {
  return (
    <section className="section" id="capabilities">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">Browser work, with useful edges</div>
            <h2>Useful things your<br /><em>agent can already do.</em></h2>
          </div>
          <p className="section-intro">
            The core is browser interaction. Supporting tools help a real session work with pages, files
            and human handoffs.
          </p>
        </div>
        <div className="capabilities">
          {capabilities.map(([index, title, description]) => (
            <article className="cap-card" key={index}>
              <span className="cap-index">{index}</span>
              <span className="little-mark" aria-hidden="true" />
              <h3>{title}</h3>
              <p>{description}</p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
