import { Section, Kicker, Lead, Grid, Card, PageHead } from "../components/Bits.jsx";
export default function License() {
  return (<>
    <PageHead kicker="License" title="Apache-2.0."
      lead="Use it, fork it, ship it, sell what you build with it." />
    <Section plain>
      <Lead>The full text ships in the repository as <code>LICENSE</code>: the standard Apache
        License 2.0, with no additions and no exceptions.</Lead>
      <Grid cols={2}>
        <Card title="What you may do">Use it commercially, modify it, distribute it, and use it privately — with no account, no key and no fee.</Card>
        <Card title="What it asks">Keep the copyright notice and the license text with any distribution, and state what you changed. There is no warranty.</Card>
      </Grid>
    </Section>
  </>);
}
