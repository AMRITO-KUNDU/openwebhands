import Image from "next/image";
import { hero } from "../data/siteContent";

export default function HeroSection() {
  return (
    <section className="hero frame" aria-labelledby="hero-title">
      <Image
        className="hero-landscape"
        src="/assets/openwebhands-landscape.webp"
        alt=""
        width={2560}
        height={1440}
        unoptimized
        priority
        sizes="100vw"
      />
      <div className="hero-copy">
        <p className="hero-kicker">{hero.eyebrow}</p>
        <h1 className="display" id="hero-title">
          <span>{hero.titleLead}</span><br />
          <span>{hero.titleAccent}</span>
        </h1>
        <p className="lead">{hero.description}</p>
        <div className="hero-actions">
          <a className="button primary" href="#install">{hero.primaryAction}<span aria-hidden="true">›</span></a>
          <a className="button secondary" href="#how">{hero.secondaryAction}<span aria-hidden="true">↓</span></a>
        </div>
        <p className="hero-truth">{hero.boundary}</p>
      </div>
    </section>
  );
}
