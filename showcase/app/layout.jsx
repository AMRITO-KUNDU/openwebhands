import "../styles/site.css";
import { siteDescription, siteTitle } from "../data/siteContent";

export const metadata = {
  title: siteTitle,
  description: siteDescription,
  applicationName: "OpenWebHands",
  openGraph: {
    title: siteTitle,
    description: siteDescription,
    type: "website",
  },
  icons: {
    icon: "/assets/logo.png",
  },
};

export const viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#ffffff",
};

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
