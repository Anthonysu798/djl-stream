# How this site is built

A static Next.js export: the landing page and the documentation. It is separate from `web/`, so nothing here ends up in the server.

- **Look.** Tokens are in `app/globals.css` and come from `DESIGN.md`. Ember (`live`) means on air and is used for nothing else: not links, buttons, focus or decoration. No gradient text, no glow without a live source, no uppercase labels, no cards inside cards. `tray` frames things to look at, `panel` holds things to read.
- **Words.** Plain sentences, sentence case, US spelling. Say only what the repository can show: no customers, ratings, benchmarks or features that don't exist. Demos say that they are demos.
- **Motion.** 120 to 280ms for controls, up to 500ms for a section coming in, once. Transform and opacity only. Everything rests under `prefers-reduced-motion`.
- **Access.** WCAG 2.2 AA, full keyboard use, 44px targets on touch screens, readable without JavaScript.
- **Links.** `next/link` and `lib/site.ts` add the address prefix. Use `asset()` for files from `public/` in plain tags.
- **Docs.** Pages are made from `docs/guide.md` and `README.md` at build time. Change the words there.
