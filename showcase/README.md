# OpenWebHands showcase

The showcase is a multi-file React application built with the Next.js App Router. It is configured for static export: the build produces a self-contained site in `out/` and does not require a Node.js server at runtime.

## Develop locally

```bash
npm install
npm run dev
```

Open the local URL printed by Next.js. The page is divided into reusable components under `components/`, integration examples under `data/`, and the shared stylesheet under `styles/`.

## Build and verify

```bash
npm run build
```

Next.js writes the static export to `out/`.

## Deploy with Vercel

If you choose to deploy this showcase, set the Vercel project's **Root Directory** to `showcase` and use the Next.js framework preset. Vercel can then run the default install and build commands. The static export is configured in `next.config.mjs`.
