import { Section, Kicker, Lead, Grid, Card, PageHead, Install } from "../components/Bits.jsx";
export default function Integrations() {
  return (<>
    <PageHead kicker="Integrations" title="Three doors, one engine."
      lead="MCP for an agent, the CLI for a shell, the SDK for a program. Nothing to sign up for." />
    <Section id="mcp" plain>
      <Kicker>MCP server</Kicker><h2>Point your agent at it.</h2>
      <Lead>Over stdio or Streamable HTTP, 13 tools by default and 39 when you ask for them. The
        default surface is 17% smaller than browser-use's and 4–6× smaller than the rest.</Lead>
      <Install />
    </Section>
    <Section id="cli">
      <Kicker>CLI</Kicker><h2>From a shell or a script.</h2>
      <Install />
      <Grid cols={2}>
        <Card title="And a skill file">Microsoft's own Playwright MCP team now points coding agents
          at CLI plus skills, because a command avoids loading a large tool schema. This ships both.</Card>
        <Card title="Every command documents itself"><code>openwebhands --help</code> lists the verbs,
          and the skill file is the reference the agent reads.</Card>
      </Grid>
    </Section>
    <Section id="sdk">
      <Kicker>Go SDK</Kicker><h2>Put the engine inside something.</h2>
      <pre>import <span style={{ color: "var(--accent)" }}>"openwebhands/contracts"</span></pre>
    </Section>
    <Section id="webmcp">
      <Kicker>WebMCP</Kicker><h2>The page's own tools, offered to agents.</h2>
      <Lead>List what a site exposes through <code>navigator.modelContext</code>, and call it —
        cheaper and steadier than driving the UI that wraps it. The API is still moving, so the
        probe asks for every name it has been given rather than assuming one.</Lead>
    </Section>
    <Section id="webhooks">
      <Kicker>Webhooks</Kicker><h2>Tell your backend, without polling.</h2>
      <Lead>Signed POSTs on every action, with the drop count carried on every payload — because a
        silent drop is how you conclude your webhook works when it does not.</Lead>
    </Section>
  </>);
}
