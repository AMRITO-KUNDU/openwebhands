import "../styles/site.css";

export const metadata = {
  title: "OpenWebHands — a browser for the agent you already run",
  description:
    "OpenWebHands gives the AI agent you already run a self-hosted Chrome or Chromium browser over MCP, CLI, Go, and Python. The agent keeps the judgment; you run the browser.",
  applicationName: "OpenWebHands",
  openGraph: {
    title: "OpenWebHands — a browser for the agent you already run",
    description:
      "Self-hosted browser I/O for external agent harnesses. Your agent decides. OpenWebHands perceives and acts.",
    type: "website",
  },
  icons: {
    icon: "/assets/logo.svg",
  },
};

export const viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#f6f6f1",
};

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
