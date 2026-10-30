import { projectLinks } from "./siteLinks";

export const defaultIntegrationKey = "mcp";

export const integrations = {
  mcp: {
    name: "MCP",
    label: "Start protected HTTP MCP",
    note: "Run init once, then start prints the authenticated endpoint and MCP client config. Keep the generated bearer token private.",
    code: "# Create a private config and HTTP bearer token\nopenwebhands init\n\n# Start the protected HTTP MCP server\nopenwebhands start",
    guide: { label: "Read the deployment guide", href: projectLinks.deployment },
  },
  cli: {
    name: "CLI",
    label: "Drive the browser from a terminal",
    note: "Run serve in one terminal; issue these browser commands from a second terminal.",
    code: "# Terminal 1: start the browser-owning daemon\nopenwebhands serve\n\n# Terminal 2: observe and act\nopenwebhands open https://example.com\nopenwebhands look\nopenwebhands click --target \"More information\"",
    guide: { label: "Read the CLI setup", href: projectLinks.cliGuide },
  },
  go: {
    name: "Go SDK",
    label: "Run the Go SDK example",
    note: "The SDK uses this repository’s Go workspace. Start Chrome or Chromium with CDP enabled; the example defaults to ws://127.0.0.1:9222 and accepts CDP_URL.",
    code: "# From the repository root\ngo run ./sdk/examples/minimal",
    guide: { label: "Read the Go SDK guide", href: projectLinks.goSdkGuide },
  },
  python: {
    name: "Python",
    label: "Use the lightweight Python client",
    note: "Build the binary first. The Python client launches it over MCP stdio and needs Chrome or Chromium available locally.",
    code: "# From the repository root\ngo build -o openwebhands ./apps/cli\npip install -e ./sdk/python\n\npython - <<'PY'\nfrom openwebhands import BrowserClient\n\nwith BrowserClient(\"./openwebhands\") as client:\n    client.initialize()\n    client.browser_navigate(\"https://example.com\")\n    print(client.browser_look())\nPY",
    guide: { label: "Read the Python client guide", href: projectLinks.pythonGuide },
  },
};
