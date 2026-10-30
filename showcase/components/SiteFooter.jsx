import Image from "next/image";
import { footerDescription } from "../data/siteContent";
import { footerLinkGroups } from "../data/siteLinks";

export default function SiteFooter() {
  return (
    <footer className="footer">
      <div className="wrap">
        <div className="footer-top">
          <div className="footer-brand">
            <a className="brand" href="#top">
              <Image src="/assets/logo.svg" alt="" width={32} height={32} unoptimized />
              <b>openwebhands</b>
            </a>
            <p>{footerDescription}</p>
          </div>
          <div className="footer-links">
            {footerLinkGroups.map((group) => (
              <div className="footer-col" key={group.title}>
                <h3>{group.title}</h3>
                {group.links.map(({ label, href }) => (
                  <a href={href} key={label} target="_blank" rel="noopener noreferrer">{label}</a>
                ))}
              </div>
            ))}
          </div>
        </div>
        <div className="footer-bottom">
          <span>OPENWEBHANDS · BROWSER I/O, NOT AN AGENT</span>
          <span>Open source · Self-hosted · Caller-owned control loop</span>
        </div>
      </div>
    </footer>
  );
}
