# Fermata Landing — 布局与内容重设计

- Date: 2026-11-29
- Version: v2
- Status: design draft only; runtime site unchanged

## Five-cell brief

1. **Subject** — People evaluating a desktop break reminder on macOS, Windows or Linux. The page must explain the product quickly, prove it with real screens, and make downloading obvious without repeating the same claims.
2. **Direction** — “Quiet editorial”: asymmetric layout, strong reading axes, real product imagery, and one dark-pine rhythm interlude. Not a card grid, not a generic SaaS page, not a second visual identity.
3. **Type** — Spectral + Noto Serif SC for display; system sans for body. Five roles: Display 72/76 (Chinese 64/74), Headline 40/44, Title 22/28, Body 16/26, Label 13/18.
4. **Color** — Existing Fermata brand tokens: paper `#f6f4ed`, ink `#171a17`, pine `#2b4a41`, terracotta `#b8432f`; dark paper `#121513`, dark ink `#ecede5`, dark pine `#24413a`, dark accent `#f0836c`. No new accent family.
5. **Memory point** — A single 25 / 5 timeline that turns the default Pomodoro rhythm into the page’s visual anchor.

## Content ownership

- Hero: offer, proof image, primary download action.
- Rhythm: default schedule only.
- Behaviour: waiting, pausing and strict mode only.
- Screens: visual proof only; captions do not repeat feature copy.
- Install: the only installation instructions on the page.
- Story: compact provenance, after the product is understood.

## Sources and borrowings

- Source: `docs/index.html`, `docs/zh/index.html`, `docs/styles.css`, `docs/images/*`.
- Borrowed: existing Fermata typography, moon mark, color roles, screenshot assets and wording.
- New structure: asymmetric editorial sections, one timeline, three behaviour rows, two-image gallery, single install block.
- No external design copied.

## Theme contract

Light and dark use the same information architecture and components with separate role mappings. Each theme is checked independently; dark is not an inversion.

- Initial theme follows `prefers-color-scheme`; the header control manually overrides it and persists the choice. The paired artboards show both outcomes.
