import { Section, Kicker, Lead, PageHead, Install, BenchTable } from "../components/Bits.jsx";
import { BRAND, SITES, RIVALS, BENCH } from "../content.js";
export default function Showcase() {
  return (<>
    <PageHead kicker="Showcase" title="See it work."
      lead="One command, and four sites measured against five rivals." />
    <Section id="demo" plain>
      <Kicker>The demo</Kicker><h2>What it is, in one command.</h2>
      <div className="shot"><img src="/demo.gif" alt="openwebhands demo" /></div>
      <div style={{ marginTop: 26 }}><Install /></div>
    </Section>
    <Section id="benchmarks">
      <Kicker>Benchmarks</Kicker><h2>Measured, not asserted.</h2>
      <div className="shot" style={{ marginBottom: 34 }}>
        <img src="/benchmark.svg" alt={`${BRAND} against four rivals`} />
      </div>
      <BenchTable SITES={SITES} RIVALS={RIVALS} BENCH={BENCH} />
    </Section>
    <Section id="runs">
      <Kicker>What people run</Kicker><h2>Nothing to hide, and nothing invented.</h2>
      <Lead>There is no customer wall here, because there are no customers yet. What there is
        instead is a reproducible benchmark, a corpus of hard fixtures that passes 9/9, and a task
        suite that passes 9/9 — all of which you can run yourself in an afternoon.</Lead>
    </Section>
  </>);
}
