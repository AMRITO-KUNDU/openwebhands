import { capabilityCards } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";

function CapabilityArt({ kind }) {
  const content = {
    observe: <><span className="art-line wide" /><span className="art-line" /><span className="art-role">heading</span><span className="art-role second">button</span><span className="art-line short" /></>,
    target: <><span className="art-target-button">Continue</span><span className="art-click-ring" /><span className="art-pointer" /></>,
    changes: <><span className="art-diff removed">− Previous state</span><span className="art-diff added">+ What changed</span><span className="art-diff added">+ New page state</span></>,
    interact: <><span className="art-form-label">E-mail</span><span className="art-input">alex@example.test</span><span className="art-form-label">Workspace</span><span className="art-input">My workspace</span><span className="art-form-button">Continue</span></>,
    tools: <><span className="art-file file-back">.csv</span><span className="art-file file-front">.pdf</span><span className="art-file-arrow">↕</span></>,
    human: <><span className="art-person" /><span className="art-handoff">Human handoff</span><span className="art-handoff-line">Live view when needed</span></>,
    batches: <><span className="art-batch">01 <b>Look</b></span><span className="art-batch">02 <b>Click</b></span><span className="art-batch">03 <b>Review</b></span></>,
    diagnose: <><span className="art-event"><i />Page event</span><span className="art-event"><i />Network event</span><span className="art-event"><i />Session recording</span><span className="art-sparkline" /></>,
  };
  return <div className={`cap-art art-${kind}`} aria-hidden="true"><div className="art-window"><span className="art-window-bar"><i /><i /><i /></span><div className="art-content">{content[kind]}</div></div></div>;
}

export default function CapabilitiesSection() {
  return (
    <section className="section capabilities-section frame" id="capabilities" aria-labelledby="capabilities-title">
      <div className="wrap">
        <div className="section-head"><h2 id="capabilities-title">Real browser work. <em>Useful building blocks.</em></h2><p>Give your harness the tools to interact—not another planner to work around.</p></div>
        <div className="capabilities">
          {capabilityCards.map((item) => (
            <article className="cap-card" key={item.id}>
              <CapabilityArt kind={item.id} /><h3>{item.title}</h3><p>{item.description}</p>
              <a className="text-link" href={projectLinks.api} target="_blank" rel="noopener noreferrer" aria-label={`Explore the API for ${item.title.toLowerCase()}`}>EXPLORE THE API <span aria-hidden="true">▸</span></a>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
