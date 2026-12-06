# Fermata documentation

Fermata (停琴) is a break reminder for the menu bar and the system tray: macOS
13+, Windows 11 and Linux, one Go process, no webview.

This directory holds two things. It is the written record of the product — what
it does, why it is shaped this way, how it is built, how it looks — and it is
the source of the project site, because GitHub Pages serves `docs/` at
[gythialy.github.io/fermata](https://gythialy.github.io/fermata/).

Because the whole directory is published, everything in it is served to every
visitor, whether or not a page links it. The page's own screenshots are in
`images/`; stills and animation kept for the record, which no page embeds, are
in `media/`. `tools/landing/lint-copy.mjs` fails when a file appears under
`images/` that the landing page does not draw.

Most of the documentation is English. The delivery ledgers and the records that
came out of a review round are in Chinese: `product/flow.md`,
`product/landing.md`, `product/feature-breakdown.md`, `product/perf.md`,
`verification/feature-map.md` and `design/visual-qa.md`; the rules that outlived
that round (in `design/ui-interaction-checklist.md`) and each specification are
English. The user-facing README is bilingual:
[English](../README.md) · [简体中文](../README.zh-Hans.md).

## Start here

| If you want to… | Read |
|---|---|
| Use the app | [README](../README.md) |
| Know what the app must do, exactly | [functional-spec.md](functional-spec.md) |
| Understand the code | [architecture.md](architecture.md) |
| Change a colour, a size or a surface | [design-system.md](design-system.md) |
| Know why a decision was made, or what is next | [product.md](product.md) |
| Build, test, localise or package it | [development.md](development.md) |
| Edit the landing page | [`landing/copy.json`](landing/copy.json) and [development.md § Landing page](development.md#landing-page) |
| See the visual reference | [product.md §11](product.md#11-visual-canvas) |

## The documents

| Document | Status | Owns |
|---|---|---|
| [product.md](product.md) | Reference | Goals, scope, decisions, milestones, compatibility, budgets, risks, the visual canvas |
| [functional-spec.md](functional-spec.md) | **Normative** | Scheduling, state machine, break and pause rules, settings fields, notifications, CLI, i18n, acceptance cases |
| [design-system.md](design-system.md) | **Normative** | Direction, the mark, design tokens, components, surfaces, cross-platform stance, accessibility, copy |
| [architecture.md](architecture.md) | As built | Package structure, data flow, state ownership, concurrency, tests, build and release |
| [development.md](development.md) | Guide | Prerequisites, make targets, i18n, fonts, icons, sounds, screenshots, animation, the landing page, CI and releases |
| [platform-acceptance.md](platform-acceptance.md) | Record | What was run on Windows and Linux, what passed, what still needs a person |

## The landing page lives here

`docs/index.html` and `docs/zh/index.html` are generated, not edited:

```
docs/landing/copy.json          every word on both pages, one file per language
tools/landing/build.mjs         the only markup; writes the two pages
tools/landing/lint-copy.mjs     copy rules: a claim stated once, no translationese, real numbers
tools/landing/verify.mjs        L0/L1 gate and the contract's steps, in a real browser
docs/design/contract.landing.json   tokens, geometry, roles, 4 stories, 4 flows, 8 steps
docs/landing-tokens.css         generated from that contract; the page names roles, never hex
docs/styles.css, docs/app.js    hand-written layout and behaviour (theme, copy button)
docs/images/                    the screenshots the landing pages use (the READMEs embed none)
docs/fonts/                     Spectral and the landing LXGW WenKai subset (woff2/ttf)
docs/icon.svg, docs/.nojekyll   favicon and the Pages switch
```

`make landing` rebuilds the pages; `make landing-check` fails when a page is
stale, when a copy rule breaks, or when the browser gate fails. The ledger for
this slice is [product/landing.md](product/landing.md).

## Design contracts and delivery records

The design system says what the app should look like. The contracts say what a
given surface actually is, in a machine-checkable form, and the ledgers record
which gate has been run.

| Path | What it is |
|---|---|
| [design/contract.json](design/contract.json) | The app's contract: tokens, geometry, type roles, features, flows. `design/tokens.css` is generated from it |
| [design/contract.landing.json](design/contract.landing.json) | The landing page's contract, same schema, separate surface |
| [product/feature-breakdown.md](product/feature-breakdown.md) | User stories and feature IDs behind the app contract |
| [product/flow.md](product/flow.md) | Delivery ledger for the app: one row per stage, each with a rerunnable command |
| [product/landing.md](product/landing.md) | Delivery ledger for the landing page |
| [product/perf.md](product/perf.md) | Performance evidence, or the explicit statement that there is no baseline |
| [verification/feature-map.md](verification/feature-map.md) | Every user-facing entry → how it is driven → the command that proves it |
| [design/visual-qa.md](design/visual-qa.md) | The visual acceptance run: coverage, gaps, contrast, the frames' commands |
| [design/ui-interaction-checklist.md](design/ui-interaction-checklist.md) | Layout, control and state rules learned from the v1.2.3 refactor |
| [design/evidence/](design/evidence/) | Local frames only — git ignores them; the commands that regenerate them are in `visual-qa.md` |

## Precedence

When two documents disagree, the narrower one wins:

1. **Behaviour** — [functional-spec.md](functional-spec.md). If the app and the
   spec disagree, that is a bug in one of them.
2. **Visuals, sizes, controls and platform shells** —
   [design-system.md](design-system.md); for a surface that has a contract, the
   contract is the narrower statement and wins inside its own surface.
3. **Code structure** — [architecture.md](architecture.md).
4. **Scope and product decisions** — [product.md](product.md).

The rule is: change the document first, then the code, then the canvas.

## Assets

| Path | What it is |
|---|---|
| [`images/`](images/) | Real screenshots and the break window's loop, rendered from the app's own views by `make screenshots` and `make animation`; English, with the Chinese set in [`images/zh-Hans/`](images/zh-Hans/) |
| [`../.github/assets/`](../.github/assets/) | Banner, social preview, mark and icon for the repository |
| [`../artifacts/fermata-ui-ux-design/`](../artifacts/) | The Open Artifact canvas indexed in [product.md §11](product.md#11-visual-canvas) |
| [`../artifacts/fermata-landing-2026-12-重设计/`](../artifacts/) | The landing page's canvas: cover, four desktop boards (EN/ZH × light/dark), a 320 px board and a flow page |

Screenshots and artwork are generated, not traced; see
[development.md](development.md) for the commands.
