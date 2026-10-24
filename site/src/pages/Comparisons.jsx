import { Section, Kicker, Lead, Card, PageHead } from "../components/Bits.jsx";
import { BRAND } from "../content.js";
const rows = [
  ["playwright", "vs Playwright MCP", "45.9× smaller on a dense page.", "Playwright MCP returns the full accessibility snapshot on every call, so context grows with the step count. On Wikipedia that is 137,095 characters against our 2,987.", "Where it wins", "It is faster to return one pre-built snapshot, and it drives Firefox and WebKit as well as Chrome."],
  ["devtools", "vs Chrome DevTools MCP", "36.3× smaller, and no secrets in the payload.", "Chrome DevTools MCP is debugging-first: performance traces, heap snapshots, Lighthouse. Excellent at that, and it sends the whole page every time.", "Where it wins", "It answers in 0.04s where we take 0.11s, because it returns one snapshot and we run the tree, the bounds pass and the delta."],
  ["browser-use", "vs browser-use", "It owns the loop. We do not.", "browser-use is an agent: give it a goal and it plans. This is the layer an agent drives. On Wikipedia our payload is 3.3× smaller; on google.com and github.com theirs is smaller than ours.", "And one real difference", "Their payload contains a card number in full, in the attribute string. Ours contains no secret at all."],
  ["public-browser", "vs public-browser", "A summary against the page.", "public-browser returns a downsampled view — 7,157 characters for a page we describe in 36,853. It is a summary, and says so. We describe all of it once, and then stop paying.", "Where it wins", "The first look, on a page you only ever visit once. Ours is cheaper from the second look onward."],
];
export default function Comparisons() {
  return (<>
    <PageHead kicker="Comparisons" title="Where we win, and where they do."
      lead="Measured in one sandbox, over each tool's own protocol, with no LLM involved." />
    <Section plain>
      <Lead>Every number here was measured in the same sandbox, on the same Chrome, at the same
        viewport, over each tool's own protocol. None of them needed an LLM.</Lead>
    </Section>
    {rows.map(([id, kicker, h2, lead, t, p], i) => (
      <Section key={id} id={id}>
        <div className={"split" + (i % 2 ? " rev" : "")}>
          <div className="txt"><Kicker>{kicker}</Kicker><h2>{h2}</h2><Lead>{lead}</Lead></div>
          <Card title={t}>{p}</Card>
        </div>
      </Section>
    ))}
  </>);
}
