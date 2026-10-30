export const siteUrl = "https://openwebhands.vercel.app";
export const siteTitle = "OpenWebHands — Self-hosted browser I/O for agents | Coming soon";
export const siteDescription =
  "OpenWebHands is building a self-hosted Chrome and Chromium browser I/O layer for agent harnesses. OpenClaw, Claude Code, and other MCP integration guides are planned; public release timing has not been announced.";

export const hero = {
  eyebrow: "IN DEVELOPMENT · SELF-HOSTED BROWSER I/O",
  titleLead: "A real browser for",
  titleAccent: "the agents you run.",
  description:
    "A self-hosted browser I/O layer designed to fit the agent stack you already use—not replace it. The public release and tested integration guides are still in development.",
  primaryAction: "Coming soon",
  secondaryAction: "Explore the integration design",
  boundary: "Planned: MCP-first · OpenClaw · Claude Code · other harnesses",
};

export const projectFacts = [
  { id: "status", label: "Project status", value: "In development" },
  { id: "integration", label: "Integration direction", value: "MCP-first" },
  { id: "deployment", label: "Deployment model", value: "Self-hosted" },
  { id: "release", label: "Public source release", value: "Planned" },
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

export const availability = {
  eyebrow: "PROJECT STATUS",
  titleLead: "Coming soon.",
  titleAccent: "Built for the stack you already run.",
  description:
    "OpenWebHands is still being built. We are simplifying local setup and validating the connector examples before a public release. No launch date has been announced.",
  cards: [
    { id: "release", title: "Public release", value: "Planned; date not announced" },
    { id: "connectors", title: "OpenClaw + Claude Code", value: "Integration guides planned" },
    { id: "local", title: "Local run and test", value: "Being simplified" },
  ],
  note:
    "The examples on this page explain the intended design; they are not a supported installation guide. There is no public waitlist or signup form yet.",
};

export const faqItems = [
  {
    id: "availability",
    initiallyOpen: true,
    question: "Can I install and use it now?",
    answer:
      "Not as a public release. The local setup and tested integration guides are still being refined. No release date has been announced.",
  },
  {
    id: "agent",
    question: "What is OpenWebHands meant to do?",
    answer:
      "It is being built as a self-hosted browser I/O layer for an external agent harness. The harness keeps the model, policies, and decision loop; OpenWebHands handles browser observation and requested actions.",
  },
  {
    id: "integrations",
    question: "Which tools are planned?",
    answer:
      "The integration direction is MCP-first, so the browser layer can fit into existing agent stacks. OpenClaw and Claude Code setup guides are planned, but are not published or verified as a public release yet.",
  },
  {
    id: "browser-location",
    question: "Where is the browser intended to run?",
    answer:
      "The design is self-hosted: OpenWebHands and Chrome or Chromium run in an environment you control. It is not a hosted browser service.",
  },
  {
    id: "waitlist",
    question: "Is there a launch date or waitlist?",
    answer:
      "No launch date or waitlist is published. This page will be updated when a tested release is ready.",
  },
];

export const footerDescription =
  "A self-hosted browser I/O layer under active development. A public source release is planned.";

export const closing = {
  titleLead: "Keep the stack you already use.",
  titleAccent: "Add browser I/O when it is ready.",
  primaryAction: "Coming soon",
  secondaryAction: "Explore planned integrations",
};
