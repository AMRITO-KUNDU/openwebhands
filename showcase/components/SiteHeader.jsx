"use client";

import Image from "next/image";
import { useEffect, useRef, useState } from "react";
import { hero } from "../data/siteContent";
import { projectLinks } from "../data/siteLinks";
import { ArrowIcon, ChevronIcon, MenuIcon } from "./Icon";

const menus = [
  {
    id: "product",
    label: "Product",
    links: [
      { label: "How it works", description: "Observe, act, and review", href: "#how" },
      { label: "Capabilities", description: "Browser I/O for your harness", href: "#capabilities" },
      { label: "Architecture", description: "A browser layer, not an agent", href: "#why" },
    ],
  },
  {
    id: "developers",
    label: "Developers",
    links: [
      { label: "Integrations", description: "MCP, CLI, Go, and Python", href: "#connect" },
      { label: "Quickstart", description: "Connect a harness and verify browser actions", href: projectLinks.quickstart },
      { label: "API reference", description: "Explore the current interface", href: projectLinks.api },
    ],
  },
  {
    id: "resources",
    label: "Resources",
    links: [
      { label: "Deployment guide", description: "Configuration and security", href: projectLinks.deployment },
      { label: "Production runbook", description: "Operating your deployment", href: projectLinks.runbook },
      { label: "FAQ", description: "Answers to common questions", href: "#faq" },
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
            <Image src="/assets/logo.png" alt="" width={38} height={38} unoptimized priority />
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
                  {menu.label}<ChevronIcon open={openMenu === menu.id} />
                </button>
                <div className="nav-popover" id={`nav-panel-${menu.id}`} hidden={openMenu !== menu.id}>
                  {menu.links.map((link) => (
                    <a key={link.label} href={link.href} onClick={closeNavigation}>
                      <strong>
                        {link.label}
                        <ArrowIcon direction={link.href.startsWith("#") ? "right" : "external"} size={14} />
                      </strong>
                      <span>{link.description}</span>
                    </a>
                  ))}
                </div>
              </div>
            ))}
            <a className="nav-docs" href={projectLinks.api} target="_blank" rel="noopener noreferrer">API reference</a>
          </nav>
          <div className="header-actions">
            <a className="header-github" href={projectLinks.repository} target="_blank" rel="noopener noreferrer">GitHub</a>
            <a className="button primary header-cta" href="#install" onClick={closeNavigation}>
              {hero.primaryAction} <ArrowIcon />
            </a>
            <button
              className="mobile-menu-button"
              type="button"
              id="mobile-menu-trigger"
              aria-expanded={mobileOpen}
              aria-controls="main-navigation"
              aria-label={mobileOpen ? "Close navigation" : "Open navigation"}
              onClick={() => { setMobileOpen(!mobileOpen); setOpenMenu(null); }}
            >
              <MenuIcon open={mobileOpen} />
            </button>
          </div>
        </div>
      </header>
    </>
  );
}
