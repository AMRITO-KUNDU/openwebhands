import { Link, NavLink, Outlet, useLocation } from "react-router-dom";
import { useEffect } from "react";
import { BRAND, REPO, NAV, FOOTER } from "../content.js";

// A single-page app does not reset the scroll position on navigation the way a real
// page load does, so a footer link to /product#engine lands at the top of /product
// and the fragment is ignored. This is the piece every SPA forgets.
function ScrollToTop() {
  const { pathname, hash } = useLocation();
  useEffect(() => {
    if (hash) {
      const el = document.getElementById(hash.slice(1));
      if (el) { el.scrollIntoView(); return; }
    }
    window.scrollTo(0, 0);
  }, [pathname, hash]);
  return null;
}

export default function Layout() {
  return (
    <>
      <ScrollToTop />
      <nav>
        <div className="wrap">
          <Link className="brand" to="/">
            <img className="mark" src="/logo.svg" alt="" width="22" height="22" />
            {BRAND}
          </Link>
          <div className="links">
            {NAV.map((n) => (
              <NavLink key={n.to} to={n.to}
                       style={({ isActive }) => (isActive ? { color: "var(--ink)", fontWeight: 600 } : undefined)}>
                {n.label}
              </NavLink>
            ))}
          </div>
          <div className="right">
            <a className="btn plain" href={REPO}>GitHub</a>
            <Link className="btn primary" to="/#install">Start for free</Link>
          </div>
        </div>
      </nav>

      <Outlet />

      <footer>
        <div className="wrap">
          <div className="wordmark">{BRAND}</div>
          <div className="cols">
            {FOOTER.map((col) => (
              <div key={col.title}>
                <h4>{col.title}</h4>
                {col.items.map(([label, to]) =>
                  to.startsWith("http") ? (
                    <a key={label} href={to}>{label}</a>
                  ) : (
                    <Link key={label} to={to}>{label}</Link>
                  )
                )}
              </div>
            ))}
          </div>
          <div className="fin">
            <div>The agent brings the judgement. {BRAND} brings the hands.</div>
            <div>Apache-2.0 · © 2026 Amrito Kundu</div>
          </div>
        </div>
      </footer>
    </>
  );
}
