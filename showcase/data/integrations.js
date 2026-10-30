export const integrations = {
  mcp: {
    name: "MCP",
    label: "Start a protected MCP server",
    note: "Every HTTP listener requires a configured bearer token. The default bind is loopback.",
    code: "# Initialize a private config and generate an HTTP bearer token\nopenwebhands init\n# Start on loopback; prints connection details\nopenwebhands start",
  },
  cli: {
    name: "CLI",
    label: "Open a page, then observe it",
    note: "The CLI supports browser operations without moving the decision loop into OpenWebHands.",
    code: "openwebhands open https://example.com\nopenwebhands look\nopenwebhands click --target \"Sign in\"",
  },
  go: {
    name: "Go SDK",
    label: "Embed the Go interfaces",
    note: "Capabilities sit behind interfaces in the Go workspace; see the repository for setup and package details.",
    code: "// Use the contracts from your Go application\nimport \"openwebhands/contracts\"",
  },
  python: {
    name: "Python",
    label: "Use the lightweight Python client",
    note: "Install the client from the repository. It communicates with the OpenWebHands binary.",
    code: "pip install -e ./sdk/python\n\n# The client communicates with the binary\nfrom openwebhands import BrowserClient",
  },
};
