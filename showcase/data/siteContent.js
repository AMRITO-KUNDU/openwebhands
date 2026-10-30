import { projectLinks } from "./siteLinks";

export const siteTitle = "OpenWebHands — real browser access for AI agents";

export const siteDescription =
  "Connect the agents you already run to Chrome or Chromium on infrastructure you control. OpenWebHands handles browser I/O while your harness stays in charge.";

export const hero = {
  eyebrow: "REAL BROWSER ACCESS · SELF-HOSTED",
  titleLead: "A real browser for",
  titleAccent: "the agents you run.",
  description:
    "Connect your existing harness to Chrome or Chromium on infrastructure you control. OpenWebHands handles browser I/O; your harness stays in charge.",
  primaryAction: "Install locally",
  secondaryAction: "How it works",
  boundary: "MCP · CLI · Go SDK · Python client",
};

export const projectFacts = [
  { id: "browser", label: "Chrome / Chromium", value: "Real browser sessions" },
  { id: "deployment", label: "Self-hosted", value: "Run on your infrastructure" },
  { id: "protocol", label: "MCP + CLI", value: "Connect to your harness" },
  { id: "libraries", label: "Go + Python", value: "Integrate with your stack" },
];

export const capabilityCards = [
  {
    id: "observe",
    title: "Understand the page",
    description: "Read a structured page description with accessible names, roles, and states.",
  },
  {
    id: "target",
    title: "Request precise actions",
    description: "Target controls by their accessible names. Ambiguous matches are not guessed.",
  },
  {
    id: "changes",
    title: "See what changed",
    description: "After the first observation, review page-state changes instead of repeating the full description.",
  },
  {
    id: "interact",
    title: "Use the real browser",
    description: "Navigate, fill forms, scroll, use the keyboard, hover, drag, and work with files.",
  },
];

export const install = {
  eyebrow: "Start on infrastructure you control",
  titleLead: "Install the browser layer.",
  titleAccent: "Keep your harness in charge.",
  description:
    "Install the binary, initialize a private configuration, then connect through MCP, the CLI, Go, or Python.",
  commandLabel: "LINUX INSTALL · THEN INITIALIZE",
  commands: `# Install the published binary\ncurl -fsSL ${projectLinks.installScript} | sh\n\n# Create a private config, then start the server\nopenwebhands init\nopenwebhands start`,
  details: [
    { id: "browser", title: "Browser", text: "Chrome or Chromium on the machine running OpenWebHands" },
    { id: "security", title: "HTTP MCP", text: "Bearer token required; loopback is the default bind" },
    { id: "control", title: "Control", text: "Your harness chooses the model and next action" },
  ],
  safetyNote:
    "OpenWebHands runs in the environment you choose. Review the deployment guide before exposing the HTTP server beyond loopback.",
};

export const faqItems = [
  {
    id: "agent",
    initiallyOpen: true,
    question: "Does OpenWebHands include an AI agent?",
    answer:
      "No. It provides browser I/O for an external harness. Your system supplies the model, policies, and decision loop.",
  },
  {
    id: "browser-location",
    question: "Where does the browser run?",
    answer:
      "You run OpenWebHands and Chrome or Chromium in an environment you manage. There is no hosted browser service to sign up for.",
  },
  {
    id: "integrations",
    question: "How can I connect my harness?",
    answer:
      "Choose MCP, the CLI, the Go SDK, or the Python client. The interface tabs link to setup guidance for each one.",
    link: { label: "Read the harness guide", hrefKey: "quickstart" },
    afterLink: " for the MCP control loop.",
  },
  {
    id: "http-security",
    question: "How is the HTTP server protected?",
    answer:
      "HTTP MCP requires a bearer token, including on loopback. The openwebhands init command creates a private configuration and generates a token; the default bind is loopback.",
    link: { label: "Read the deployment guide", hrefKey: "deployment" },
    afterLink: " before exposing the server beyond loopback.",
  },
];

export const footerDescription =
  "A self-hosted browser layer for the agent systems you already run. Apache-2.0.";

export const closing = {
  titleLead: "Give your agent a browser.",
  titleAccent: "Keep control of the stack.",
  primaryAction: "View the source",
  secondaryAction: "Read the quickstart",
};
