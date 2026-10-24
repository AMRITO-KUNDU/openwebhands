import { Section, Kicker, Lead, Card, PageHead } from "../components/Bits.jsx";
const rows = [
  ["research", "Research", "Multi-page reading without the re-reading.", "A research agent visits the same page twice more often than anyone admits. The second visit costs the difference, which on a dense page is a fraction of the first.", "What it looks like", "Wikipedia: 2,987 characters for us, 9,762 for browser-use, 137,095 for Playwright MCP."],
  ["forms", "Forms and checkout", "Fill it, submit it, prove it landed.", "Every field is addressed by its visible name. A step that fails names the step rather than the whole batch, and assert proves the state instead of assuming it.", "Covered by the task suite", "Login, a three-step checkout, and an ambiguous click — all pass, 9/9."],
  ["testing", "Testing and QA", "A browser that says what it is throwing.", "Console errors, failed requests and dialogs are surfaced rather than left for the agent to notice. A page that throws will misbehave, and you find out now.", "Deterministic by construction", "Elements are addressed by name and role, so a class rename does not turn a passing test into a failing one."],
  ["auth", "Authenticated work", "Sign in without leaking the secret.", "Values a field holds are redacted out of everything the model sees — including the text child of the field, which is where a card number was still being read from after the field itself had been cleared.", "And a real finding", "browser-use's payload contains a card number in full, in the attribute string. Ours contains no secret at all."],
  ["data", "Data extraction", "The page as text, not as a DOM dump.", "The readable content a person would take away, or every node as an object with its role, name, value, state, action and depth.", "Both, on request", "read for the content, objects for the whole tree."],
];
export default function Solutions() {
  return (<>
    <PageHead kicker="Solutions" title="What people run it for."
      lead="Five jobs, and the reason each one is cheaper here than it is elsewhere." />
    {rows.map(([id, kicker, h2, lead, t, p], i) => (
      <Section key={id} id={id} plain={i === 0}>
        <div className={"split" + (i % 2 ? " rev" : "")}>
          <div className="txt">
            <Kicker>{kicker}</Kicker><h2>{h2}</h2><Lead>{lead}</Lead>
          </div>
          <Card title={t}>{p}</Card>
        </div>
      </Section>
    ))}
  </>);
}
