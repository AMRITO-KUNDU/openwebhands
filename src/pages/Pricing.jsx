import { Link } from "react-router-dom";
import { Section, Kicker, Lead, Grid, Card, PageHead } from "../components/Bits.jsx";
import { BRAND } from "../content.js";
export default function Pricing() {
  return (<>
    <PageHead kicker="Pricing" title="Free. There is no second tier."
      lead="Apache-2.0, on your hardware, with no meter between you and it." />
    <Section plain>
      <Lead>{BRAND} is Apache-2.0 and runs on your hardware. There is no account, no metering and
        no license check, so there is nothing to charge for.</Lead>
      <Grid cols={2}>
        <Card n="SELF-HOSTED" title="Free, forever">
          Every capability, unlimited sessions, unlimited pages. You supply the machine and the Chrome.
          <div style={{ marginTop: 20 }}><Link className="btn primary" to="/#install">Install it</Link></div>
        </Card>
        <Card n="WHAT YOU BUY ELSEWHERE" title="Infrastructure">
          Residential proxies, managed stealth, browser pools and CAPTCHA solving at scale are
          networks and accounts, not code. This project clears the two challenge types that need no
          account, and leaves the rest to you.
        </Card>
      </Grid>
      <div style={{ marginTop: 52 }}>
        <Kicker>Why free</Kicker>
        <Lead>Because the part that costs money in this category is not the browser layer. Charging
          for the layer would put a meter between you and a thing that runs on your own machine.</Lead>
      </div>
    </Section>
  </>);
}
