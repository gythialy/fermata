# DIRECTION — Fermata Landing, 2026-12

- 2026-12-05 · v3（中文按中文习惯重写，截图按语言成对，节奏图改为按分钟等比）

## Five-cell brief

1. **Audience** — People evaluating a desktop break reminder on macOS, Windows or
   Linux. They arrive not knowing the product, and leave either downloading the
   right build or knowing why they will not.
2. **Direction** — Quiet editorial. One claim per section, real product captures,
   nothing repeated. Not a feature grid, not a SaaS template, and not a second
   visual identity beside the app's.
3. **Type** — Spectral for Latin and the LXGW WenKai subset for Han — the same
   pair the app bundles, so a screenshot and the page it sits on agree. Five
   roles: display 68/72, headline 38/46, title 20/28, body 16/27, label 13/18.
4. **Color** — The app's own roles, through `docs/design/contract.landing.json`
   and the generated `docs/landing-tokens.css`: paper `#F6F4ED` / `#121513`, ink
   `#171A17` / `#ECEDE5`, vermilion `#B8432F` / `#F0836C`, break field
   `#2B4A41` / `#24413A`. No page-only colour, and no hex in the page or its CSS.
5. **Memory point** — The default rhythm as one proportional bar: a five-minute
   break really is one thirty-second of the column, so the picture cannot claim a
   rhythm the sentence under it does not.

## Content ownership

Each claim belongs to exactly one section, and `tools/landing/lint-copy.mjs`
fails the build when two sections say the same thing.

- Hero: what it is, and the download.
- Rhythm: the default schedule and that every number is editable.
- Behaviour: when a break holds, pauses, or refuses to move.
- Screens: the four settings pages and the long break, by name only.
- Install: the three platforms, one command, and the signing caveats.
- Provenance: the name, once, at the foot of the page.

## Paired delivery

- **Language** — each page draws its own captures: `docs/images/` for English,
  `docs/images/zh-Hans/` for Chinese. `tools/landing/verify.mjs` checks that every
  image on a page comes from that page's own directory.
- **Theme** — light and dark are separate mappings, checked separately. The
  popover ships both appearances and `[data-theme]` picks one, because a light
  panel on a dark page is not the app.

## Sources and borrowings

- Source: the app's own views, rendered by `make screenshots`.
- Borrowed: Fermata's typography, moon mark, colour roles and the copy voice from
  `docs/design-system.md` §8.
- New: the proportional rhythm bar, the five-section structure, and the
  generate-from-one-copy-file build. No external design copied.

## What this canvas is not

The four screen boards hold full-page PNGs that `verify.mjs` rendered, so they
match the implementation pixel for pixel. That makes them evidence, not a
before-you-build sketch: to review a change before it is written, open a new
canvas and draw it per `04-plan-canvas`.
