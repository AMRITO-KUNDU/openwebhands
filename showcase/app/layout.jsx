import "../styles/site.css";
import { siteDescription, siteTitle, siteUrl } from "../data/siteContent";

export const metadata = {
  metadataBase: new URL(siteUrl),
  title: siteTitle,
  description: siteDescription,
  applicationName: "OpenWebHands",
  alternates: {
    canonical: "/",
  },
  robots: {
    index: true,
    follow: true,
  },
  openGraph: {
    title: siteTitle,
    description: siteDescription,
    url: siteUrl,
    siteName: "OpenWebHands",
    type: "website",
    images: [
      {
        url: "/assets/openwebhands-landscape.webp",
        width: 2560,
        height: 1440,
        alt: "OpenWebHands self-hosted browser I/O design, coming soon",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: siteTitle,
    description: siteDescription,
    images: ["/assets/openwebhands-landscape.webp"],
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
