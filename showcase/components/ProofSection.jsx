const benchmarkUrl =
  "https://github.com/AMRITO-KUNDU/openwebhands/blob/main/docs/benchmarks/2026-10-28-partial-live-task-snapshot.md";

export default function ProofSection() {
  return (
    <section className="section proof" id="proof">
      <div className="wrap proof-grid">
        <div className="proof-mark">
          <div className="proof-number">12<span>/12</span></div>
          <div className="proof-label">SCHEDULED RUNS PASSED</div>
        </div>
        <div className="proof-copy">
          <div className="eyebrow section-kicker">One snapshot · six workflows</div>
          <h2>A measured result—<br /><em>with its limits in view.</em></h2>
          <p>
            In one matched snapshot, OpenWebHands passed 12 of 12 scheduled task runs across six public
            workflows, with two runs per workflow and the same external controller. That is a result for
            this setup—not a general ranking or a guarantee for every site.
          </p>
          <div className="proof-badges" aria-label="Benchmark scope">
            <span>6 workflows</span><span>2 runs each</span><span>1 external controller</span><span>Apache-2.0</span>
          </div>
          <p className="proof-foot">Skyvern was not scored in this snapshot. The source lists methods, task definitions, and raw results.</p>
          <a className="text-link" href={benchmarkUrl} target="_blank" rel="noreferrer">
            Read the methods and raw results <span aria-hidden="true">↗</span>
          </a>
        </div>
      </div>
    </section>
  );
}
