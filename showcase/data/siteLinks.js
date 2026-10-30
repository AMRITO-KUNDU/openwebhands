export const repositoryUrl = "https://github.com/AMRITO-KUNDU/openwebhands";

export const projectLinks = {
  repository: repositoryUrl,
  installScript: "https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh",
  quickstart: `${repositoryUrl}/blob/main/README.md#quickstart`,
  api: `${repositoryUrl}/blob/main/docs/API.md`,
  deployment: `${repositoryUrl}/blob/main/docs/DEPLOYMENT.md`,
  harness: `${repositoryUrl}/blob/main/docs/HARNESS.md`,
  runbook: `${repositoryUrl}/blob/main/docs/RUNBOOK.md`,
  benchmark: `${repositoryUrl}/blob/main/docs/benchmarks/2026-10-28-partial-live-task-snapshot.md`,
  contributing: `${repositoryUrl}/blob/main/CONTRIBUTING.md`,
  license: `${repositoryUrl}/blob/main/LICENSE`,
};

export const navigationLinks = [
  { id: "fit", label: "How it fits", href: "#how" },
  { id: "updates", label: "Page updates", href: "#why" },
  { id: "capabilities", label: "Capabilities", href: "#capabilities" },
  { id: "connect", label: "Connect", href: "#connect" },
  { id: "evidence", label: "Evidence", href: "#proof" },
  { id: "faq", label: "FAQ", href: "#faq" },
];

export const footerLinkGroups = [
  {
    title: "Build",
    links: [
      { label: "Source code", href: projectLinks.repository },
      { label: "Quickstart", href: projectLinks.quickstart },
      { label: "API reference", href: projectLinks.api },
    ],
  },
  {
    title: "Operate",
    links: [
      { label: "Deployment", href: projectLinks.deployment },
      { label: "Harness guide", href: projectLinks.harness },
      { label: "Runbook", href: projectLinks.runbook },
    ],
  },
  {
    title: "Understand",
    links: [
      { label: "Benchmark methods", href: projectLinks.benchmark },
      { label: "Contributing", href: projectLinks.contributing },
      { label: "Apache-2.0 license", href: projectLinks.license },
    ],
  },
];
