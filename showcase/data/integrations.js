export const defaultIntegrationKey = "mcp";

export const integrations = {
  mcp: {
    name: "MCP",
    label: "Start a protected MCP server",
    note: "HTTP MCP requires a configured bearer token. The default bind is loopback.",
    code: "# Initialize a private config and generate an HTTP bearer token\nopenwebhands init\n\n# Start the server on loopback\nopenwebhands start",
  },
  cli: {
    name: "CLI",
    label: "Observe a page, then act",
    note: "The CLI exposes browser operations; your harness retains the decision loop.",
    code: "openwebhands open https://example.com\nopenwebhands look\nopenwebhands click --target \"Sign in\"",
  },
  go: {
    name: "Go SDK",
    label: "Use the Go contracts",
    note: "The browser and other capabilities sit behind interfaces in the Go workspace.",
    code: "import \"openwebhands/contracts\"",
  },
  python: {
    name: "Python",
    label: "Use the lightweight Python client",
    note: "Install from the repository; the client communicates with the OpenWebHands binary.",
    code: "pip install -e ./sdk/python\n\nfrom openwebhands import BrowserClient\n\nwith BrowserClient(\"./openwebhands\") as client:\n    client.initialize()\n    print(client.list_tools())",
  },
};
