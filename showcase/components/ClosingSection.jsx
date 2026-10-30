const repositoryUrl = "https://github.com/AMRITO-KUNDU/openwebhands";

export default function ClosingSection() {
  return (
    <section className="closing">
      <div className="wrap closing-row">
        <h2>Keep the agent you chose.<br /><em>Add the browser it needs.</em></h2>
        <div className="closing-actions">
          <a className="button primary" href={repositoryUrl} target="_blank" rel="noreferrer">
            Explore OpenWebHands <span className="arrow">↗</span>
          </a>
          <a className="button" href="#install">Start locally <span className="arrow">↑</span></a>
        </div>
      </div>
    </section>
  );
}
