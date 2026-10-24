import { Link } from "react-router-dom";
import { Section, Kicker, Lead, Buttons } from "../components/Bits.jsx";
export default function NotFound() {
  return (
    <Section plain>
      <Kicker>404</Kicker>
      <h1 style={{ fontSize: "clamp(32px,4.4vw,52px)" }}>No page here.</h1>
      <Lead>That URL does not match anything. It may have moved, or the link may be wrong.</Lead>
      <Buttons left>
        <Link className="btn primary" to="/">Back to the start</Link>
        <Link className="btn outline" to="/resources">The guides</Link>
      </Buttons>
    </Section>
  );
}
