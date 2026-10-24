import { Link } from "react-router-dom";
import { Section, Kicker, Lead, Grid, Card, PageHead } from "../components/Bits.jsx";
export default function Resources() {
  return (<>
    <PageHead kicker="Resources" title="The guides."
      lead="Everything you need after the first command." />
    <Section id="docs" plain>
      <Kicker>Documentation</Kicker><h2>The guides.</h2>
      <Grid cols={3}>
        <Card title="Product" to="/product" cta="Read it">How the engine is put together.</Card>
        <Card title="Integrations" to="/integrations" cta="Read it">MCP, CLI, SDK, WebMCP, webhooks.</Card>
        <Card title="Comparisons" to="/comparisons" cta="Read it">Against the four tools you would otherwise use.</Card>
      </Grid>
    </Section>
    <Section id="deploy">
      <Kicker>Deployment</Kicker><h2>Run it where you run things.</h2>
      <Lead>One binary and a Chrome. Start unauthenticated, then add the token, then pick a host —
        and read the memory number first, because it rules out most free tiers.</Lead>
      <table>
        <thead><tr><th>host</th><th>free tier</th><th>will it run a browser?</th></tr></thead>
        <tbody>
          <tr><td>Oracle Cloud Always Free</td><td>4 ARM cores, 24 GB, always free</td><td>Yes</td></tr>
          <tr><td>Hugging Face Spaces</td><td>Docker space, 2 vCPU, 16 GB</td><td>Yes</td></tr>
          <tr><td>Fly.io</td><td>small shared VMs</td><td>Only with more memory</td></tr>
          <tr><td>Render</td><td>512 MB</td><td>No — Chrome would be killed</td></tr>
        </tbody>
      </table>
      <p className="tiny" style={{ marginTop: 16 }}>A headless Chromium with a page open sits around
        1.4 GB. That single number decides the host.</p>
    </Section>
    <Section id="changelog">
      <Kicker>Changelog</Kicker><h2>What changed, and why.</h2>
      <Lead>Every commit message in this repository explains the cause rather than the diff —
        including the three failures the release pipeline had, each visible only after the one
        before it was fixed.</Lead>
      <div className="cta" style={{ justifyContent: "flex-start" }}>
        <a className="btn outline" href="https://github.com/AMRITO-KUNDU/openwebhands/commits/master">Read the history</a>
      </div>
    </Section>
    <Section id="security">
      <Kicker>Security</Kicker><h2>Report it privately.</h2>
      <Lead>Security problems go through the policy rather than a public issue. What is already
        known: values a sensitive field holds are redacted out of everything the model sees, and
        every token is compared in constant time with no early exit.</Lead>
      <div className="cta" style={{ justifyContent: "flex-start" }}>
        <Link className="btn outline" to="/security">The security policy</Link>
      </div>
    </Section>
  </>);
}
