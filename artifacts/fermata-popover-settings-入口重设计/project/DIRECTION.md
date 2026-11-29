# DIRECTION — Fermata Popover Settings Entry

- 2026-11-29 · v2（Settings 图标改为标准齿轮轮廓）
- 2026-11-29 · v1（Settings 全宽图标行，移除重复分隔线）

## Five-cell brief

1. **Audience** — Fermata macOS menu-bar users checking the next break and opening Settings from the flyout.
2. **Direction** — Quiet native utility. AppKit-like material, paper-and-ink content, vermilion only for the primary action. Not a card stack.
3. **Type** — 34/40 countdown, 13/19 action labels, 12/17 Settings row, 11/16 helper copy, 10/14 state header.
4. **Color** — Existing Fermata roles: light ground `#F6F4ED`, dark ground `#121513`; accents `#B8432F` / `#F0836C`; text `#171A17` / `#ECEDE5`.
5. **Memory point** — Settings is a full-width 32px row with gear icon, label, and right chevron; there is no divider above it.

## Layout contract

- Flyout content keeps the existing 320px width and 16px padding.
- Countdown, ruler, detail, and two action buttons keep their current hierarchy.
- Settings row: 32px high, full width, 8px horizontal padding, 8px icon/label gap; the gear uses a standard 16px cog outline rather than radial strokes.
- Default row has a subtle surface tint and no border; hover uses `SurfaceHover`.
- No `ui.Divider` and no text underline in the footer.
- Strict break states still omit Settings.

## M3 → MyGo mapping

| M3 role / pattern | Project token | MyGo expression |
|---|---|---|
| `onSurface` | `t.Text` | countdown and action labels |
| `onSurfaceVariant` | `t.TextMuted` | state header, helper copy, gear/chevron |
| `primary` | `t.Accent` | primary action and ruler fill |
| `surfaceContainerLow` | `t.Surface` | Settings row default tint |
| `surfaceContainer` | `t.SurfaceHover` | Settings row hover |
| Icon action | 32px row | `ui.ButtonBase` + gear and chevron glyphs |

## Project exceptions

- The macOS flyout frame, material, corners, shadow, and arrow remain system-owned.
- The Settings row uses a subtle tint instead of a separator to avoid duplicate lines.
- No new motion is introduced beyond the existing hover underline removal; the row uses a direct background state.

## Source and borrowing

- Source: `internal/popover/popover.go`, `internal/theme/theme.go`, and the existing Fermata popover artboards.
- Borrowed: 320px flyout geometry, header mark, ruler, action hierarchy, paper/ink palette.
- Changed: footer only — divider removed, text link replaced by a full-width icon row.

## Verification

- Open Artifact `check`: 0 problems.
- One Open Artifact snapshot captured both light and dark artboards; no clipping or missing colors observed.
- Contrast: light helper `5.66:1`, dark helper `7.87:1`, light primary label `5.41:1`, dark primary label `6.14:1`.
