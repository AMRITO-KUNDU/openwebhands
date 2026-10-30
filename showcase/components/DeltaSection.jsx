import Image from "next/image";
import { projectLinks } from "../data/siteLinks";
import { ArrowIcon } from "./Icon";

export default function DeltaSection() {
  return (
    <>
      <div className="pixel-divider frame" aria-hidden="true"><i /><i /><i /><i /></div>
      <section className="bridge-section frame" id="why" aria-labelledby="delta-title">
        <div className="bridge-copy">
          <h2 id="delta-title"><mark>Give your agent a browser.<br />Keep its decision loop.</mark></h2>
          <p>OpenWebHands connects your existing harness to Chrome or Chromium on infrastructure you manage.</p>
          <p>Your model, policies, and next action remain yours to choose.</p>
          <p className="bridge-label">BROWSER I/O, WITH A CLEAR BOUNDARY</p>
          <ul className="bridge-list">
            <li>Deploy the browser layer in your environment</li>
            <li>Request actions against page controls by name</li>
            <li>Review page-state changes with your harness</li>
          </ul>
          <a className="text-link" href={projectLinks.harness} target="_blank" rel="noopener noreferrer">Explore the integration model <ArrowIcon direction="external" size={14} /></a>
        </div>
        <figure className="bridge-art">
          <Image src="/assets/openwebhands-computer.webp" alt="Pixel-art illustration of a computer showing how an external harness connects to a browser through OpenWebHands." width={2304} height={1536} unoptimized sizes="(max-width: 760px) 100vw, 55vw" />
          <figcaption>YOUR HARNESS <ArrowIcon size={13} /> OPENWEBHANDS <ArrowIcon size={13} /> YOUR BROWSER</figcaption>
        </figure>
      </section>
    </>
  );
}
