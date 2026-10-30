export const repositoryUrl = "https://github.com/AMRITO-KUNDU/openwebhands";

export const projectLinks = {
  repository: repositoryUrl,
  installScript: "https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh",
  quickstart: `${repositoryUrl}/blob/main/README.md#get-started`,
  api: `${repositoryUrl}/blob/main/docs/API.md`,
  deployment: `${repositoryUrl}/blob/main/docs/DEPLOYMENT.md`,
  harness: `${repositoryUrl}/blob/main/docs/HARNESS.md`,
  runbook: `${repositoryUrl}/blob/main/docs/RUNBOOK.md`,
  contributing: `${repositoryUrl}/blob/main/CONTRIBUTING.md`,
  license: `${repositoryUrl}/blob/main/LICENSE`,
};

export const navigationLinks = [
  { id: "fit", label: "How it works", href: "#how" },
  { id: "capabilities", label: "Capabilities", href: "#capabilities" },
  { id: "connect", label: "Integrations", href: "#connect" },
  { id: "install", label: "Get started", href: "#install" },
];

export const footerLinkGroups = [
  {
    title: "Product",
    links: [
      { label: "How it works", href: "#how" },
      { label: "Integrations", href: "#connect" },
      { label: "API reference", href: projectLinks.api },
    ],
  },
  {
    title: "Operate",
    links: [
      { label: "Quickstart", href: projectLinks.quickstart },
      { label: "Deployment guide", href: projectLinks.deployment },
      { label: "Production runbook", href: projectLinks.runbook },
    ],
  },
  {
    title: "Project",
    links: [
      { label: "Source code", href: projectLinks.repository },
      { label: "Contributing", href: projectLinks.contributing },
      { label: "Apache-2.0 license", href: projectLinks.license },
    ],
  },
];
