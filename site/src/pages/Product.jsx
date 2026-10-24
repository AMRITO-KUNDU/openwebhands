import { Section, Kicker, Lead, Grid, Card, PageHead, Install } from "../components/Bits.jsx";
export default function Product() {
  return (<>
    <PageHead kicker="Product" title="A browser layer, not an agent."
      lead="It perceives and acts. Your agent decides. That is the whole division, and it is enforced by a test." />
    <Section id="engine" plain>
      <Kicker>The engine</Kicker><h2>One binary, a real Chrome, and no meter.</h2>
      <Lead>There is no planner, no autonomous task runner, and no built-in model. Your agent
        decides; OpenWebHands perceives and acts. That is enforced by a test rather than by intention.</Lead>
      <Grid cols={3}>
        <Card title="Real Chrome">Driven over the Chrome DevTools Protocol, not a headless reimplementation. What works in your browser works here.</Card>
        <Card title="Element targeting">Acts on elements, not pixels — so a redesign does not break a flow, and there is no cursor to animate.</Card>
        <Card title="Self-hosted">No account, no telemetry, no license check. Nothing reaches out, which is why it works air-gapped.</Card>
      </Grid>
    </Section>
    <Section id="perception">
      <Kicker>Perception</Kicker><h2>Describe it once. Then only what changed.</h2>
      <Lead>The first look describes the whole page. Every look after that reports the difference,
        because after an action that is the only part the caller does not already know.</Lead>
      <Grid cols={2}>
        <Card title="Structure">Reading order, role, name, value, state and the action each element will take — in words.</Card>
        <Card title="Compact">Only what can be acted on, one line each. The cheapest way to see what a page offers.</Card>
      </Grid>
    </Section>
    <Section id="actions">
      <Kicker>Actions</Kicker><h2>Every action a real page needs.</h2>
      <Grid cols={3}>
        <Card title="Click, hover, drag">By name, with the destination carried when it matters.</Card>
        <Card title="Fill, select, upload">Forms, file inputs, and what a page hands back.</Card>
        <Card title="Keys and scroll">Chords, Enter, Escape, Tab, and the part of the page below the fold.</Card>
        <Card title="Tabs and dialogs">A click that opens a window is followed; a dialog is reported rather than swallowed.</Card>
        <Card title="Download and PDF">What a click produces, and a page exported as a document.</Card>
        <Card title="Eval and assert">Reach the page directly, and prove a state rather than assume it.</Card>
      </Grid>
    </Section>
    <Section id="recording">
      <Kicker>Recording and reporting</Kicker><h2>The run nobody was watching.</h2>
      <Lead>A live view is for watching. This is the other half: the session that died at 2am, and
        the step that quietly did the wrong thing.</Lead>
      <Grid cols={3}>
        <Card title="Session recording">Frames to disk with a manifest, and an MP4 when ffmpeg is present.</Card>
        <Card title="Webhooks">Signed POSTs on every action, with a bounded queue so a slow endpoint cannot stall a click.</Card>
        <Card title="An event stream">SSE, for a person watching: a browser tab, a terminal, a progress bar.</Card>
      </Grid>
    </Section>
    <Section id="plugins">
      <Kicker>Architecture</Kicker><h2>Every capability is a plugin.</h2>
      <Lead>The browser, the mapper, the extraction and the protocol all sit behind an interface in
        <code>contracts</code>. Swapping one is a line in <code>go.work</code>, not a refactor.</Lead>
      <Install />
    </Section>
  </>);
}
