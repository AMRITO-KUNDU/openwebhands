import { Section, Kicker, Lead, Grid, Card, PageHead, Buttons } from "../components/Bits.jsx";
import { BRAND, REPO } from "../content.js";
export default function Company() {
  return (<>
    <PageHead kicker="Company" title="Built in the open."
      lead="Pre-1.0, Apache-2.0, and honest about what is not done yet." />
    <Section plain>
      <Lead>{BRAND} is pre-1.0 and built in the open. Interfaces may change between minor versions
        until 1.0, and the README says which parts are compile-verified but not yet run live.</Lead>
      <Grid cols={3}>
        <Card title="License">Apache-2.0. Use it, fork it, ship it.</Card>
        <Card title="Contributing">See the contributing guide. Report security problems privately.</Card>
        <Card title="Citation">If you use it in research, cite it. The BibTeX is in the README.</Card>
      </Grid>
    </Section>
    <Section id="contact">
      <Kicker>Contact</Kicker><h2>Issues and discussions.</h2>
      <Lead>Bugs go to issues, questions go to discussions, and security problems go through the policy.</Lead>
      <Buttons left>
        <a className="btn primary" href={`${REPO}/issues`}>Open an issue</a>
        <a className="btn outline" href={`${REPO}/discussions`}>Discussions</a>
      </Buttons>
    </Section>
  </>);
}
