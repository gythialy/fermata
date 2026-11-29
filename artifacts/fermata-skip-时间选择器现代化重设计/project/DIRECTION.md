# Fermata Skip Time Picker — v1

Date: 2026-11-29

## Five-cell brief

1. **Audience and task** — Fermata desktop users editing a skip period in Settings → Schedule → Exceptions. The control must make exact 24-hour time entry fast with mouse or keyboard.
2. **Direction** — “Quiet precision”: a compact outlined trigger opens a focused numeric time panel. It is not a clock dial, a mobile wheel, or a decorative card.
3. **Type scale** — 32/40 display numerals; 16/24 panel value; 14/20 body; 12/16 labels; 11/16 helper copy. System UI font with tabular numerals.
4. **Color** — Fermata roles only: paper ground, ink text, vermilion primary, primary-container selection, outline borders, error/error-container validation. Dark uses the project dark scheme, not an inversion.
5. **Memory point** — Two large numeric columns separated by a colon; the active column is the only tonal fill.

## M3 → MyGo mapping

| M3 role / pattern | Fermata token | MyGo expression | Verification |
|---|---|---|---|
| Outlined time field | `surface-container` + `outline` | 88×32 `ButtonBase` | geometry test |
| Popover container | `surface` / `surface-high` + `outline-variant` | `PopoverBase` | light/dark snapshot |
| Active numeric segment | `primary-container` + `on-primary-container` | custom column with `t.Selection` + `t.Accent` | contrast |
| Primary action | `primary` + `on-primary` | filled Done button | contrast |
| Error feedback | `error` + `error-container` | inline icon + text, Done disabled | contrast + recovery |
| Focus | `focus` | 2px ring with 2px offset | keyboard evidence |

## Project exceptions

- MyGo has no desktop M3 time-picker widget; this is a custom popover composed from existing primitives.
- The trigger remains 88px to preserve the approved Schedule row alignment; the panel may extend below it.
- Hour and minute use large arrow targets instead of a clock dial because exact entry and keyboard stepping are the primary tasks.

## States

Default, hover, focus-visible, open, active hour/minute, disabled, invalid, and reduced-motion are represented. Error copy identifies the conflict and keeps the last valid value recoverable.

## Source and evidence

- Source: Fermata `docs/design-system.md` role tokens and the approved Schedule Exceptions artifact.
- Borrowed structure: Material 3 time input and popover semantics; no third-party screen copied.
- Evidence: paired Open Artifact boards and one snapshot pass; numeric contrast is supplementary.
