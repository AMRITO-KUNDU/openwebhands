import Image from "next/image";
import { projectLinks } from "../data/siteLinks";

export default function DeltaSection() {
  return (
    <>
      <div className="pixel-divider frame" aria-hidden="true"><i /><i /><i /><i /></div>
      <section className="bridge-section frame" id="why" aria-labelledby="delta-title">
        <div className="bridge-copy">
          <h2 id="delta-title"><mark>Your agent brings the judgment.<br />We bring the browser.</mark></h2>
          <p>Keep the model, planner, and policies you already use.</p>
          <p>OpenWebHands connects your harness to Chrome or Chromium on infrastructure you manage.</p>
          <p className="bridge-label">A <mark>BROWSER LAYER</mark>, NOT ANOTHER <mark>AGENT</mark></p>
          <ul className="bridge-list">
            <li>Describes pages in reading order</li><li>Acts on explicit requests from your harness</li><li>Reports what changed after the first look</li><li>Keeps the next decision with the caller</li>
          </ul>
          <a className="text-link" href={projectLinks.harness} target="_blank" rel="noopener noreferrer">UNDERSTAND THE BOUNDARY <span aria-hidden="true">▸</span></a>
        </div>
        <figure className="bridge-art">
          <Image src="/assets/openwebhands-computer.webp" alt="Original pixel-art illustration of a retro computer with a browser window and a flowing input-output ribbon." width={2304} height={1536} unoptimized sizes="(max-width: 760px) 100vw, 55vw" />
          <figcaption>YOUR HARNESS <span aria-hidden="true">→</span> OPENWEBHANDS <span aria-hidden="true">→</span> CHROME / CHROMIUM</figcaption>
        </figure>
      </section>
    </>
  );
}
