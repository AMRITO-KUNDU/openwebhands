// One place for the navigation and the footer, so twelve pages cannot disagree
// about the header — which is the failure mode of twelve hand-written HTML files.

export const BRAND = "OpenWebHands";
export const REPO = "https://github.com/AMRITO-KUNDU/openwebhands";

export const NAV = [
  { label: "Product", to: "/product" },
  { label: "Solutions", to: "/solutions" },
  { label: "Showcase", to: "/showcase" },
  { label: "Resources", to: "/resources" },
  { label: "Pricing", to: "/pricing" },
];

export const FOOTER = [
  { title: "Product", items: [
    ["The engine", "/product#engine"], ["Perception", "/product#perception"],
    ["Actions", "/product#actions"], ["Recording", "/product#recording"],
    ["Plugin architecture", "/product#plugins"]] },
  { title: "Integrations", items: [
    ["MCP server", "/integrations#mcp"], ["CLI", "/integrations#cli"],
    ["Go SDK", "/integrations#sdk"], ["WebMCP", "/integrations#webmcp"],
    ["Webhooks", "/integrations#webhooks"]] },
  { title: "Resources", items: [
    ["Documentation", "/resources#docs"], ["Benchmarks", "/#benchmarks"],
    ["Changelog", "/resources#changelog"], ["Deployment", "/resources#deploy"],
    ["Security", "/security"]] },
  { title: "Solutions", items: [
    ["Research", "/solutions#research"], ["Forms and checkout", "/solutions#forms"],
    ["Testing and QA", "/solutions#testing"], ["Authenticated work", "/solutions#auth"],
    ["Data extraction", "/solutions#data"]] },
  { title: "Showcase", items: [
    ["The demo", "/showcase#demo"], ["Benchmarks", "/showcase#benchmarks"],
    ["What people run", "/showcase#runs"]] },
  { title: "Company", items: [
    ["About", "/company"], ["License", "/license"],
    ["Contributing", "/contributing"], ["Security", "/security"],
    ["Contact", "/company#contact"]] },
  { title: "Connect", items: [
    ["GitHub", REPO], ["Issues", "/company#contact"], ["Discussions", "/company#contact"]] },
  { title: "Comparisons", items: [
    ["vs Playwright MCP", "/comparisons#playwright"],
    ["vs Chrome DevTools MCP", "/comparisons#devtools"],
    ["vs browser-use", "/comparisons#browser-use"],
    ["vs public-browser", "/comparisons#public-browser"]] },
];

export const INSTALL = "curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/master/install.sh | sh";

// The benchmark, in one place. Every number here was measured in the same sandbox,
// on the same Chrome, at the same viewport, over each tool's own protocol.
export const SITES = ["google.com", "bing.com", "wikipedia.org", "github.com"];
export const RIVALS = ["OpenWebHands", "browser-use", "public-browser", "Chrome DevTools MCP", "Playwright MCP"];
export const BENCH = [
  [1849, 1140, 2832, 3390, 4095],
  [1701, 2648, 1940, 2434, 5745],
  [2987, 9762, 6912, 108548, 137095],
  [4769, 3586, 6982, 22280, 48045],
];
