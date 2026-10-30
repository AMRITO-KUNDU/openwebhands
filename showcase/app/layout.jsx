import "../styles/site.css";

export const metadata = {
  title: "OpenWebHands — give your agent a browser",
  description:
    "A self-hosted browser layer for external agent harnesses. OpenWebHands gives the agent you already run a real Chrome or Chromium browser over MCP, CLI, Go, and Python.",
  applicationName: "OpenWebHands",
  openGraph: {
    title: "OpenWebHands — give your agent a browser",
    description:
      "Self-hosted browser I/O for external agent harnesses. Your agent decides; OpenWebHands handles the browser.",
    type: "website",
  },
  icons: {
    icon: "/assets/logo.svg",
  },
};

export const viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#f2f1eb",
};

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
