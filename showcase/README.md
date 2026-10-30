# OpenWebHands showcase

The showcase is a multi-file React application built with the Next.js App Router. It is configured for static export: the build produces a self-contained site in `out/` and does not require a Node.js server at runtime.

## Develop locally

```bash
npm install
npm run dev
```

Open the local URL printed by Next.js. Presentational sections live under `components/`. Keep reviewed page copy and repeatable content records in `data/siteContent.js`, canonical repository/documentation destinations and navigation in `data/siteLinks.js`, and integration examples in `data/integrations.js`. Prefer stable item IDs and explicit optional fields over array-position checks so content edits do not silently change behavior.

## Build and verify

```bash
npm run build
```

Next.js writes the static export to `out/`. Check the page at desktop and narrow mobile widths after changing layout or copy; the header stays sticky and the page uses anchor navigation.

## Deploy with Vercel

If you choose to deploy this showcase, set the Vercel project's **Root Directory** to `showcase` and use the Next.js framework preset. Vercel can then run the default install and build commands. The static export is configured in `next.config.mjs`.
