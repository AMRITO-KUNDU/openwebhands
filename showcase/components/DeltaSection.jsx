import Image from "next/image";

export default function DeltaSection() {
  return (
    <>
      <div className="pixel-divider frame" aria-hidden="true"><i /><i /><i /><i /></div>
      <section className="bridge-section frame" id="why" aria-labelledby="delta-title">
        <div className="bridge-copy">
          <h2 id="delta-title"><mark>Give your agent a browser.<br />Keep its decision loop.</mark></h2>
          <p>OpenWebHands is being built to connect an external harness to Chrome or Chromium on infrastructure you manage.</p>
          <p>Your model, policies, and next action remain yours to choose when the integration is ready.</p>
          <p className="bridge-label">BROWSER I/O, WITH A CLEAR BOUNDARY</p>
          <ul className="bridge-list">
            <li>Deploy the browser layer in your environment</li>
            <li>Request actions against page controls by name</li>
            <li>Review page-state changes with your harness</li>
          </ul>
          <p className="bridge-status">The integration model is a design preview. Public setup guides are coming soon.</p>
        </div>
        <figure className="bridge-art bridge-photo">
          <div className="bridge-photo-frame">
            <Image
              src="/assets/developer-at-work.webp"
              alt="A developer working at a desk with code open on two monitors."
              width={1600}
              height={1200}
              unoptimized
              sizes="(max-width: 760px) calc(100vw - 58px), 45vw"
            />
            <div className="bridge-photo-note" aria-hidden="true">
              <span>ILLUSTRATIVE WORKFLOW</span>
              <strong>Observe <i /> Act <i /> Review</strong>
            </div>
          </div>
          <figcaption>
            <span>Photo by </span>
            <a href="https://www.pexels.com/photo/man-coding-on-computers-sitting-at-desk-16129703/" target="_blank" rel="noreferrer">Lisa Fotios / Pexels</a>
            <span> · </span>
            <a href="https://help.pexels.com/hc/en-us/articles/360042295174-What-is-the-license-of-the-photos-and-videos-on-Pexels" target="_blank" rel="noreferrer">Pexels License</a>
            <span> · Illustrative photo, not product UI</span>
          </figcaption>
        </figure>
      </section>
    </>
  );
}
