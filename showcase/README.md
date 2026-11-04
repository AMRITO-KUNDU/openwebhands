# OpenWebHands showcase

The showcase is a multi-file React application built with the Next.js App Router. It is configured for static export: the build produces a self-contained site in `out/` and does not require a Node.js server at runtime.

## Develop locally

```bash
npm install
npm run dev
```

Open the local URL printed by Next.js. Presentational sections live under `components/`. Product and Coming Soon copy lives in `data/siteContent.js`, on-page footer links in `data/siteLinks.js`, and the planned-integration status cards in `components/IntegrationsSection.jsx`.

## Product status and visual system

The public page is a pre-release design preview. Keep the Coming Soon status, planned-versus-verified distinction, and absence of a launch date clear. Do not link visitors to private repository documents or show executable setup instructions before the relevant client/version has been tested and released.

The interface uses framed sections, pale blue-gray hairlines, orange headline highlights, original pixel-textured artwork, and locally hosted Inter typography. Shared responsive styles live in `styles/site.css`. The two original WebP illustrations and one locally hosted Pexels photo are in `public/assets/`; photo source and license notes are in `ASSETS.md`. The Inter webfont and its SIL Open Font License are in `public/fonts/`.

The browser example is an explicitly labelled illustration, not a live browser session. Its observe/action/review tabs support keyboard navigation and auto-advance every five seconds unless reduced motion is preferred; cycling pauses while the pointer or keyboard focus is within the demo. The header includes desktop dropdowns and a mobile menu; FAQ disclosures use native HTML.

## Build and verify

```bash
npm run build
python3 -m http.server 3000 --directory out
```

The second command serves the actual production export. Check desktop and narrow phone widths for horizontal overflow, legible copy, loaded illustrations and fonts, and sticky-header anchor placement. Exercise the desktop dropdowns, mobile navigation, observe/action/review examples, project-status cards, and FAQ disclosures. A successful build alone does not verify browser interaction.

The static export should include the canonical homepage metadata, `robots.txt`, and the one-page sitemap. Check `out/index.html`, `out/robots.txt`, and `out/sitemap.xml` after each production build.

## Deploy with Vercel

For an existing or new Vercel project, set **Root Directory** to `showcase` and use the Next.js framework preset. The default install and build commands work with the static-export configuration in `next.config.mjs`.
