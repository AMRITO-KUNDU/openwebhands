import Image from "next/image";
import { footerDescription } from "../data/siteContent";
import { footerLinkGroups } from "../data/siteLinks";

export default function SiteFooter() {
  return (
    <footer className="footer">
      <div className="wrap">
        <div className="footer-top">
          <div className="footer-brand">
            <a className="brand" href="#top" aria-label="OpenWebHands home">
              <Image src="/assets/logo.png" alt="" width={32} height={32} unoptimized />
              <b>OpenWebHands</b>
            </a>
            <p>{footerDescription}</p>
          </div>
          <div className="footer-links">
            {footerLinkGroups.map((group) => (
              <div className="footer-col" key={group.title}>
                <h3>{group.title}</h3>
                {group.links.map(({ label, href }) => (
                  <a href={href} key={label} target={href.startsWith("#") ? undefined : "_blank"} rel={href.startsWith("#") ? undefined : "noopener noreferrer"}>{label}</a>
                ))}
              </div>
            ))}
          </div>
        </div>
        <div className="footer-bottom">
          <span>OPENWEBHANDS · REAL BROWSER ACCESS</span>
          <span>Self-hosted · Open source · Apache-2.0</span>
        </div>
      </div>
    </footer>
  );
}
