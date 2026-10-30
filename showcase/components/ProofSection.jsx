const benchmarkUrl =
  "https://github.com/AMRITO-KUNDU/openwebhands/blob/main/docs/benchmarks/2026-10-28-partial-live-task-snapshot.md";

export default function ProofSection() {
  return (
    <section className="section proof" id="proof">
      <div className="wrap proof-grid">
        <div className="proof-number">12/12<span> scheduled runs passed</span></div>
        <div className="proof-copy">
          <div className="eyebrow section-kicker">A result with its conditions attached</div>
          <h2>Evidence is more useful<br />when the scope is visible.</h2>
          <p>
            In one matched snapshot, OpenWebHands passed 12 of 12 scheduled task runs across six public
            workflows, with two runs per workflow and the same external controller. That is a result for
            this setup—not a general ranking or a guarantee for every site.
          </p>
          <p className="proof-foot">Six workflows · two runs each · one external controller · Skyvern not scored in this snapshot</p>
          <a className="text-link" href={benchmarkUrl} target="_blank" rel="noreferrer">
            Read methods, task definitions and raw results <span aria-hidden="true">↗</span>
          </a>
        </div>
      </div>
    </section>
  );
}
