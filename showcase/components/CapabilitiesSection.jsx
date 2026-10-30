import { capabilityCards } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";
import { ArrowIcon } from "./Icon";

function CapabilityArt({ kind }) {
  const content = {
    observe: <><span className="art-line wide" /><span className="art-line" /><span className="art-role">heading</span><span className="art-role second">button</span><span className="art-line short" /></>,
    target: <><span className="art-target-button">Continue</span><span className="art-click-ring" /><span className="art-pointer" /></>,
    changes: <><span className="art-diff removed">− Previous state</span><span className="art-diff added">+ What changed</span><span className="art-diff added">+ New page state</span></>,
    interact: <><span className="art-form-label">E-mail</span><span className="art-input">alex@example.test</span><span className="art-form-label">Workspace</span><span className="art-input">My workspace</span><span className="art-form-button">Continue</span></>,
  };
  return <div className={`cap-art art-${kind}`} aria-hidden="true"><div className="art-window"><span className="art-window-bar"><i /><i /><i /></span><div className="art-content">{content[kind]}</div></div></div>;
}

export default function CapabilitiesSection() {
  return (
    <section className="section capabilities-section frame" id="capabilities" aria-labelledby="capabilities-title">
      <div className="wrap">
        <div className="section-head">
          <h2 id="capabilities-title">The essentials for <em>real browser work.</em></h2>
          <p>Structured observations and explicit actions, designed to fit the agent stack you already run.</p>
        </div>
        <div className="capabilities">
          {capabilityCards.map((item) => (
            <article className="cap-card" key={item.id}>
              <CapabilityArt kind={item.id} />
              <h3>{item.title}</h3>
              <p>{item.description}</p>
              <a className="text-link" href={projectLinks.api} target="_blank" rel="noopener noreferrer" aria-label={`Explore the API for ${item.title.toLowerCase()}`}>
                API details <ArrowIcon direction="external" size={14} />
              </a>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
