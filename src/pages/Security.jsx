import { Section, Kicker, Lead, Grid, Card, PageHead } from "../components/Bits.jsx";
export default function Security() {
  return (<>
    <PageHead kicker="Security" title="Report it privately."
      lead="Through the policy, not a public issue." />
    <Section plain>
      <Lead>Security problems go through the policy rather than a public issue, so there is a
        window to fix it before it is a headline.</Lead>
      <Grid cols={2}>
        <Card title="What is already true">Values a sensitive field holds are redacted out of everything the model sees — including the text child of the field, which is where a secret was still being read from after the field itself had been cleared. Every token is compared in constant time with no early exit.</Card>
        <Card title="What it does not claim">It does not bypass any site's security, and it ships no proxy network. Where a page asks for a human it hands the check over rather than pretending to be one.</Card>
      </Grid>
    </Section>
  </>);
}
