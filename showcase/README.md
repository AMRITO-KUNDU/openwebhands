# OpenWebHands showcase

The showcase is a multi-file React application built with the Next.js App Router. It is configured for static export: the build produces a self-contained site in `out/` and does not require a Node.js server at runtime.

## Develop locally

```bash
npm install
npm run dev
```

Open the local URL printed by Next.js. Presentational sections live under `components/`. Keep reviewed page copy and repeatable content records in `data/siteContent.js`, canonical repository/documentation destinations in `data/siteLinks.js`, and integration examples in `data/integrations.js`.

## Visual system and product boundary

The interface uses white framed sections, pale blue-gray hairlines, orange headline highlights, black pill buttons, original pixel-textured artwork, and locally hosted Inter typography. Shared responsive styles live in `styles/site.css`. The two original WebP illustrations are in `public/assets/`; the Inter webfont and its SIL Open Font License are in `public/fonts/`.

The browser example is an explicitly labelled illustration, not a live browser session. Its observe/action/review tabs and the four integration-example tabs support keyboard navigation. The header includes desktop dropdowns and a mobile menu; copy controls report their actual result; FAQ disclosures use native HTML.

Keep OpenWebHands' scope explicit: it is a self-hosted browser-I/O layer, not an autonomous agent or hosted browser service. The external harness owns decisions. Preserve installation prerequisites, HTTP bearer-token requirements, and the measured benchmark's adjacent limitations when editing copy. Do not add customer endorsements or generalized performance claims without evidence.

## Build and verify

```bash
npm run build
python3 -m http.server 3000 --directory out
```

The second command serves the actual production export. Check desktop and narrow phone widths for horizontal overflow, legible copy, loaded illustrations and fonts, and sticky-header anchor placement. Exercise the desktop dropdowns, mobile navigation, observe/action/review examples, all four integration tabs and their keyboard controls, copy buttons, and FAQ disclosures. A successful build alone does not verify browser interaction.

## Deploy with Vercel

For an existing or new Vercel project, set **Root Directory** to `showcase` and use the Next.js framework preset. The default install and build commands work with the static-export configuration in `next.config.mjs`.
