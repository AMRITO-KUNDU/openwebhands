"use client";

import Image from "next/image";
import { useEffect, useRef, useState } from "react";
import { projectLinks } from "../data/siteLinks";

const menus = [
  {
    id: "platform",
    label: "Platform",
    links: [
      { label: "How it works", description: "Look, act, and review the change", href: "#how" },
      { label: "The browser layer", description: "A clear boundary for your harness", href: "#why" },
      { label: "Capabilities", description: "The tools behind a real browser session", href: "#capabilities" },
    ],
  },
  {
    id: "developers",
    label: "Developers",
    links: [
      { label: "Connect your harness", description: "MCP, CLI, Go, and Python", href: "#connect" },
      { label: "Quickstart", description: "Install and run it yourself", href: "#install" },
      { label: "API reference", description: "Explore the current tool surface", href: projectLinks.api },
    ],
  },
  {
    id: "resources",
    label: "Resources",
    links: [
      { label: "Evidence", description: "A measured snapshot, with its limits", href: "#proof" },
      { label: "FAQ", description: "The useful details before you start", href: "#faq" },
      { label: "Deployment guide", description: "Configuration and authentication", href: projectLinks.deployment },
    ],
  },
];

export default function SiteHeader() {
  const [openMenu, setOpenMenu] = useState(null);
  const [mobileOpen, setMobileOpen] = useState(false);
  const headerRef = useRef(null);

  useEffect(() => {
    function closeOutside(event) {
      if (!headerRef.current?.contains(event.target)) {
        setOpenMenu(null);
        setMobileOpen(false);
      }
    }
    document.addEventListener("pointerdown", closeOutside);
    return () => document.removeEventListener("pointerdown", closeOutside);
  }, []);

  function closeNavigation() {
    setOpenMenu(null);
    setMobileOpen(false);
  }

  function handleEscape(event) {
    if (event.key !== "Escape") return;
    const menuButton = openMenu && document.getElementById(`nav-trigger-${openMenu}`);
    setOpenMenu(null);
    setMobileOpen(false);
    (menuButton || document.getElementById("mobile-menu-trigger"))?.focus();
  }

  return (
    <>
      <a className="skip-link" href="#top">Skip to content</a>
      <header className="site-header" ref={headerRef} onKeyDown={handleEscape}>
        <div className="header-row wrap">
          <a className="brand" href="#top" aria-label="OpenWebHands home" onClick={closeNavigation}>
            <Image src="/assets/logo.svg" alt="" width={38} height={38} unoptimized priority />
            <b>OpenWebHands</b>
          </a>
          <nav className={`nav-links${mobileOpen ? " is-open" : ""}`} id="main-navigation" aria-label="Main navigation">
            {menus.map((menu) => (
              <div className="nav-dropdown" key={menu.id}>
                <button
                  id={`nav-trigger-${menu.id}`}
                  className="nav-trigger"
                  type="button"
                  aria-expanded={openMenu === menu.id}
                  aria-controls={`nav-panel-${menu.id}`}
                  onClick={() => setOpenMenu(openMenu === menu.id ? null : menu.id)}
                >
                  {menu.label}<span className="nav-chevron" aria-hidden="true">⌄</span>
                </button>
                <div className="nav-popover" id={`nav-panel-${menu.id}`} hidden={openMenu !== menu.id}>
                  {menu.links.map((link) => (
                    <a key={link.label} href={link.href} onClick={closeNavigation}>
                      <strong>{link.label}<span aria-hidden="true">↗</span></strong>
                      <span>{link.description}</span>
                    </a>
                  ))}
                </div>
              </div>
            ))}
            <a className="nav-docs" href={projectLinks.quickstart} target="_blank" rel="noopener noreferrer">Docs</a>
          </nav>
          <div className="header-actions">
            <a className="header-github" href={projectLinks.repository} target="_blank" rel="noopener noreferrer">GitHub</a>
            <a className="button primary header-cta" href="#install" onClick={closeNavigation}>Get started <span aria-hidden="true">›</span></a>
            <button
              className="mobile-menu-button"
              type="button"
              id="mobile-menu-trigger"
              aria-expanded={mobileOpen}
              aria-controls="main-navigation"
              aria-label={mobileOpen ? "Close navigation" : "Open navigation"}
              onClick={() => { setMobileOpen(!mobileOpen); setOpenMenu(null); }}
            ><span aria-hidden="true">{mobileOpen ? "−" : "+"}</span></button>
          </div>
        </div>
      </header>
    </>
  );
}
