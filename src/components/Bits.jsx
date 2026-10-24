// The small primitives every page is built from. Named here so a page reads as
// content rather than as markup.
import { Link } from "react-router-dom";
import { INSTALL } from "../content.js";

export const Section = ({ id, plain, children }) => (
  <section id={id} className={plain ? "plain" : undefined}><div className="wrap">{children}</div></section>
);

export const Kicker = ({ children }) => <p className="kicker">{children}</p>;

export const Lead = ({ children }) => <p className="lead">{children}</p>;

export const Grid = ({ cols = 3, children }) => <div className={`grid g${cols}`}>{children}</div>;

export const Card = ({ n, title, to, cta, children }) => (
  <div className="card">
    {n && <div className="n">{n}</div>}
    <h3>{title}</h3>
    <p>{children}</p>
    {to && <div style={{ marginTop: 18 }}><Link className="btn outline" to={to}>{cta || "See how"}</Link></div>}
  </div>
);

export const Buttons = ({ left, children }) => (
  <div className="cta" style={left ? { justifyContent: "flex-start" } : undefined}>{children}</div>
);

export const Install = () => (
  <pre><span className="c"># Linux, amd64 or arm64. Verifies the checksum.</span>{"\n"}{INSTALL}</pre>
);

// The shell every subpage opens with.
export const PageHead = ({ kicker, title, lead }) => (
  <header style={{ padding: "72px 0 48px", textAlign: "left" }}>
    <div className="wrap">
      <Kicker>{kicker}</Kicker>
      <h1 style={{ fontSize: "clamp(32px,4.4vw,52px)" }}>{title}</h1>
      <Lead>{lead}</Lead>
    </div>
  </header>
);

// The benchmark table, from the numbers in content.js so the site and the README
// cannot disagree about them.
export const BenchTable = ({ SITES, RIVALS, BENCH }) => (
  <table>
    <thead>
      <tr><th>site</th>{RIVALS.map((r) => <th key={r} className="num">{r}</th>)}</tr>
    </thead>
    <tbody>
      {SITES.map((site, i) => (
        <tr key={site}>
          <td>{site}</td>
          {BENCH[i].map((v, j) => <td key={j} className="num">{v.toLocaleString()}</td>)}
        </tr>
      ))}
    </tbody>
  </table>
);
