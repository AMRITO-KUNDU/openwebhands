import Image from "next/image";
import { hero } from "../data/siteContent";
import { ArrowIcon } from "./Icon";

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
          <span className="status-badge" role="status">{hero.primaryAction}</span>
          <a className="button secondary" href="#connect">
            {hero.secondaryAction}<ArrowIcon />
          </a>
        </div>
        <p className="hero-truth">{hero.boundary}</p>
      </div>
    </section>
  );
}
