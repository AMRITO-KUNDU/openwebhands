const repositoryUrl = "https://github.com/AMRITO-KUNDU/openwebhands";

const linkGroups = [
  {
    title: "Build",
    links: [
      ["Source code", repositoryUrl],
      ["Quickstart", `${repositoryUrl}/blob/main/README.md`],
      ["API reference", `${repositoryUrl}/blob/main/docs/API.md`],
    ],
  },
  {
    title: "Operate",
    links: [
      ["Deployment", `${repositoryUrl}/blob/main/docs/DEPLOYMENT.md`],
      ["Harness guide", `${repositoryUrl}/blob/main/docs/HARNESS.md`],
      ["Runbook", `${repositoryUrl}/blob/main/docs/RUNBOOK.md`],
    ],
  },
  {
    title: "Understand",
    links: [
      ["Benchmark methods", `${repositoryUrl}/blob/main/docs/benchmarks/2026-10-28-partial-live-task-snapshot.md`],
      ["Contributing", `${repositoryUrl}/blob/main/CONTRIBUTING.md`],
      ["Apache-2.0 license", `${repositoryUrl}/blob/main/LICENSE`],
    ],
  },
];

export default function SiteFooter() {
  return (
    <footer className="footer">
      <div className="wrap">
        <div className="footer-top">
          <div className="footer-brand">
            <a className="brand" href="#top">
              <img src="/assets/logo.svg" alt="" />
              <b>openwebhands</b>
            </a>
            <p>A self-hosted browser layer for external agent harnesses. Apache-2.0. Built for people who want to run the browser themselves.</p>
          </div>
          <div className="footer-links">
            {linkGroups.map((group) => (
              <div className="footer-col" key={group.title}>
                <h3>{group.title}</h3>
                {group.links.map(([label, href]) => (
                  <a href={href} key={label} target="_blank" rel="noreferrer">{label}</a>
                ))}
              </div>
            ))}
          </div>
        </div>
        <div className="footer-bottom">
          <span>OPENWEBHANDS · BROWSER I/O, NOT AN AGENT</span>
          <span>Open source · Self-hosted · Caller-owned control loop</span>
        </div>
      </div>
    </footer>
  );
}
