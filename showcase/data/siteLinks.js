export const repositorySlug = "AMRITO-KUNDU/openwebhands";
export const repositoryBranch = "main";
export const repositoryUrl = `https://github.com/${repositorySlug}`;
const rawRepositoryUrl = `https://raw.githubusercontent.com/${repositorySlug}/${repositoryBranch}`;

export const projectLinks = {
  repository: repositoryUrl,
  installScript: `${rawRepositoryUrl}/install.sh`,
  installation: `${repositoryUrl}/blob/${repositoryBranch}/README.md#get-started`,
  quickstart: `${repositoryUrl}/blob/${repositoryBranch}/docs/HARNESS.md`,
  cliGuide: `${repositoryUrl}/blob/${repositoryBranch}/README.md#use-the-cli`,
  goSdkGuide: `${repositoryUrl}/blob/${repositoryBranch}/docs/GO_SDK.md`,
  pythonGuide: `${repositoryUrl}/blob/${repositoryBranch}/sdk/python/README.md`,
  api: `${repositoryUrl}/blob/${repositoryBranch}/docs/API.md`,
  deployment: `${repositoryUrl}/blob/${repositoryBranch}/docs/DEPLOYMENT.md`,
  harness: `${repositoryUrl}/blob/${repositoryBranch}/docs/HARNESS.md`,
  runbook: `${repositoryUrl}/blob/${repositoryBranch}/docs/RUNBOOK.md`,
  contributing: `${repositoryUrl}/blob/${repositoryBranch}/CONTRIBUTING.md`,
  license: `${repositoryUrl}/blob/${repositoryBranch}/LICENSE`,
};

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
