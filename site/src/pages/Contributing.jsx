import { Section, Kicker, Lead, Grid, Card, PageHead } from "../components/Bits.jsx";
export default function Contributing() {
  return (<>
    <PageHead kicker="Contributing" title="Send a patch."
      lead="Issues and pull requests are welcome." />
    <Section plain>
      <Lead>The one house rule worth knowing before you write anything:
        <strong> a commit message explains the cause, not the diff</strong>. Several of the messages
        in this repository describe a bug that was only visible after the one before it was fixed,
        and that is the part worth writing down.</Lead>
      <Grid cols={3}>
        <Card title="Before you start">Read <code>AGENTS.md</code> — the working notes for contributors and coding agents, including the invariants the tests enforce.</Card>
        <Card title="Tests"><code>scripts/live-test.py</code> drives a real Chrome end to end; <code>scripts/corpus-test.py</code> runs the hard fixtures. Both should be green.</Card>
        <Card title="Security">Report a vulnerability through the security policy, never in a public issue.</Card>
      </Grid>
    </Section>
  </>);
}
