# DIRECTION — Fermata Appearance Sounds

- 2026-11-29 · v2（Preview 改为 40px 图标按钮，Start/End 固定网格对齐）

## Five-cell brief

1. **Audience** — Fermata desktop users adjusting break sounds in Settings → Appearance.
2. **Direction** — Quiet, precise native settings. Paper-and-ink surfaces, fine separators, vermilion only for actionable controls. Not a dashboard, not a card stack.
3. **Type** — 22/28 page title, 13/19 setting labels, 11/16 helper copy and text buttons, 10/14 swatch captions. The break preview keeps the existing serif voice.
4. **Color** — Existing Fermata roles: light ground `#F6F4ED`, dark ground `#121513`; accents `#B8432F` / `#F0836C`. Dark is mapped separately, never inverted.
5. **Memory point** — Start, End, Volume and Mute share one 180-unit right-hand control column. Every control ends on the same vertical baseline.

## M3 → MyGo mapping

| M3 role / pattern | Project token | MyGo expression | Verification |
|---|---|---|---|
| `onSurface` | `t.Text` | `ui.Text(...).TextColor(t.Text)` | body contrast in light/dark |
| `onSurfaceVariant` | `t.TextMuted` | helper text and section label | helper contrast in light/dark |
| `outlineVariant` | `t.Border` | existing 1px separators and select borders | visible at 1px in both themes |
| `primary` | `t.Accent` | Preview icon, slider fill, switch-on | control contrast in both themes |
| `surface` | `t.Surface` | select and segmented control surface | disabled/hover states remain legible |
| Settings list row | `minRow = 44` | `row(...)` plus a fixed 180-unit control wrapper | right-edge geometry test |
| One of many | `ui.Select` | 132-unit select inside the control column | keyboard and accessible name retained |
| Icon action | `ui.Button` + drawn play glyph | 40×40 preview button with accessible name and tooltip | identical Start/End geometry and disabled state |
| Value in a range | `ui.Slider` | 126-unit slider plus 44-unit value | percentage stays tabular and right aligned |
| On/off setting | `ui.Switch` | right aligned inside the 180-unit column | master switch stays enabled when muted |

## Project exceptions

- The existing 13/19 setting-label token is retained even though the generic canvas guideline prefers 14px body copy; this is an established Fermata token, not an undecided size.
- The desktop settings window keeps its native MyGo controls and fine 1px separators rather than adopting Android-only component shapes.
- No new motion is introduced. MyGo's existing Switch timing remains unchanged.

## Source and borrowing

- Source: `internal/prefs/appearance.go`, `internal/prefs/rows.go`, `internal/theme/theme.go`, and the existing Fermata Appearance artboard.
- Borrowed: the existing sidebar, page hierarchy, break preview, swatches, separators, and semantic color roles.
- Changed: only the Sounds control lane and the missing Start preview action.
