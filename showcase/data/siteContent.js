import { projectLinks } from "./siteLinks";

export const siteTitle = "OpenWebHands — self-hosted browser I/O for agent harnesses";

export const siteDescription =
  "Connect an external agent harness to real Chrome or Chromium on infrastructure you manage. OpenWebHands handles browser I/O; your harness decides what happens next.";

export const hero = {
  eyebrow: "Self-hosted browser I/O · Open source",
  titleLead: "Give your agent",
  titleAccent: "hands for the web.",
  description:
    "OpenWebHands connects your harness to real Chrome or Chromium. Your agent decides. We handle the browser.",
  primaryAction: "Start locally",
  secondaryAction: "See how it works",
  boundary: "Your infrastructure. Your decision loop. No built-in agent.",
};

export const projectFacts = [
  { id: "mcp", label: "MCP", value: "Stdio + HTTP" },
  { id: "cli", label: "CLI", value: "Shell + daemon" },
  { id: "go", label: "Go", value: "Embeddable SDK" },
  { id: "python", label: "Python", value: "Lightweight client" },
  { id: "browser", label: "Chromium", value: "Real browser I/O" },
  { id: "license", label: "Apache 2.0", value: "Open source" },
];

export const flowStages = [
  {
    id: "harness",
    label: "01 / YOUR HARNESS",
    icon: "◎",
    title: "The agent and its policies",
    description: "Bring the model, planner, credentials and rules you already use.",
  },
  {
    id: "browser-layer",
    label: "02 / SELF-HOSTED",
    icon: "◉",
    title: "OpenWebHands",
    description: "Describe pages, perform requested browser actions and return results.",
    focus: true,
  },
  {
    id: "browser",
    label: "03 / YOUR BROWSER",
    icon: "▣",
    title: "Chrome or Chromium",
    description: "The browser runs wherever you deploy and configure the layer.",
  },
];

export const deltaContent = {
  eyebrow: "Page updates, not another decision-maker",
  titleLead: "Keep what changed.",
  titleAccent: "Your harness chooses what to do next.",
  description:
    "The first observation describes the page. After an action, later observations report page-state changes since the previous look. Your harness decides whether that update calls for another action.",
  note: "Less repeated page context. The control loop stays yours.",
  steps: [
    { id: "observe", number: "01", title: "Look at the page", description: "Get a page description with roles, states and available actions." },
    { id: "act", number: "02", title: "Request an action", description: "Target an element by its accessible name." },
    { id: "update", number: "03", title: "Review the update", description: "See what changed; your harness makes the next decision." },
  ],
};

export const capabilityCards = [
  {
    id: "observe",
    index: "01 / OBSERVE",
    title: "Read pages in order",
    description: "See page elements with their roles, states and available actions in plain language.",
  },
  {
    id: "target",
    index: "02 / TARGET",
    title: "Act by accessible name",
    description: "Use the label a person sees. Ambiguous matches are refused rather than guessed.",
  },
  {
    id: "changes",
    index: "03 / TRACK",
    title: "See page-state changes",
    description: "After the first look, later observations report what changed since the previous one.",
  },
  {
    id: "interact",
    index: "04 / INTERACT",
    title: "Use the real page",
    description: "Scroll, hover, drag, type, press keys and interact with forms.",
  },
  {
    id: "tools",
    index: "05 / CONNECT",
    title: "Work with files and page tools",
    description: "Handle uploads, downloads, readable page text and WebMCP tools a site exposes.",
  },
  {
    id: "human",
    index: "06 / HAND OFF",
    title: "Bring a person in when needed",
    description: "Live view and handoff can help with supported challenges; human intervention is not guaranteed.",
  },
  {
    id: "batches",
    index: "07 / COMPOSE",
    title: "Make steps composable",
    description: "Send a typed action batch. Each step resolves against the current page and returns its result.",
  },
  {
    id: "diagnose",
    index: "08 / INSPECT",
    title: "Inspect your browser runs",
    description: "Use session recording, browser events, and device or network emulation in your own setup.",
  },
];

export const proof = {
  value: "12",
  denominator: "/12",
  label: "SCHEDULED RUNS PASSED",
  eyebrow: "One snapshot · six workflows",
  titleLead: "A measured result.",
  titleAccent: "Its limits stay in view.",
  description:
    "In one matched snapshot, OpenWebHands passed 12 of 12 scheduled task runs across six public workflows, with two runs per workflow and the same external controller. This describes that setup—not a general ranking or a guarantee for every site.",
  scope: ["6 public workflows", "2 runs each", "1 external controller", "Apache-2.0"],
  caveat: "Skyvern was not scored in this snapshot. The source includes methods, task definitions and raw results.",
};

export const install = {
  eyebrow: "Start on infrastructure you manage",
  titleLead: "Bring your harness.",
  titleAccent: "Run your own browser.",
  description:
    "Install the Linux binary, initialize a private config, then connect through the interface that fits your harness.",
  commandLabel: "LINUX INSTALL · THEN INITIALIZE",
  commands: `# Install the published binary\ncurl -fsSL ${projectLinks.installScript} | sh\n\n# Create a private config, then start the server\nopenwebhands init\nopenwebhands start`,
  details: [
    { id: "browser", title: "Browser required", text: "Chrome or Chromium on the machine running OpenWebHands" },
    { id: "model", title: "Model API key", text: "Not used by OpenWebHands" },
    { id: "http", title: "HTTP MCP", text: "A configured bearer token is required, including on loopback" },
    { id: "source", title: "Build option", text: "Build from source if that suits your deployment" },
  ],
  safetyNote:
    "This is a browser layer, not a managed service. The browser makes requests to the sites you choose; optional integrations may have their own data flows.",
};

export const faqItems = [
  {
    id: "decision-loop",
    initiallyOpen: true,
    question: "Does OpenWebHands decide what the agent should do?",
    answer:
      "No. It does not include a built-in model, goal planner or autonomous task runner. Your external harness owns the decision loop; OpenWebHands provides browser I/O.",
  },
  {
    id: "browser-location",
    question: "Where does the browser run?",
    answer:
      "You run OpenWebHands and Chrome or Chromium on a machine or deployment you manage. There is no hosted browser service to sign up for.",
  },
  {
    id: "account-and-token",
    question: "Do I need an account or a model-provider API key?",
    answer:
      "No cloud account or model-provider API key is required. HTTP MCP still requires a bearer token to protect the server, including on loopback.",
    link: { label: "Read the deployment guide", hrefKey: "deployment" },
    afterLink: " before exposing the server beyond loopback.",
  },
  {
    id: "human-handoff",
    question: "What if a browser session needs a person?",
    answer:
      "Some QR, verification or other challenge steps can be handed off with a live view when a person is needed. Support is limited and not guaranteed; it does not grant permission to access a site. Follow the site's rules and stop when access is denied.",
  },
  {
    id: "benchmark",
    question: "Is the benchmark a product ranking?",
    answer:
      "No. It covers six specific workflows, two runs per workflow and one shared controller. Other pages, harnesses and conditions can produce different outcomes; the benchmark source explains its methods and limits.",
    link: { label: "Read the benchmark methods", hrefKey: "benchmark" },
  },
];

export const footerDescription =
  "A self-hosted browser I/O layer for external agent harnesses. Apache-2.0. Built for people who want to run the browser themselves.";

export const closing = {
  titleLead: "Keep the agent you chose.",
  titleAccent: "Add the browser it needs.",
  primaryAction: "Explore the source",
  secondaryAction: "Start locally",
};
