# DIRECTION — Fermata Schedule Exceptions

- 2026-11-29 · v8（删除重复的 Summary 区）
- 2026-11-29 · v7（Summary 压缩为单行节奏描述）
- 2026-11-29 · v6（时间选择、添加图标、App 图标完善）
- 2026-11-29 · v5（增删元素统一，App 改为系统应用选择器）
- 2026-11-29 · v4（App exclusions 操作合并为三态分段 + 删除图标）
- 2026-11-29 · v3（删除 App exclusions 与 Summary 之间的重复分隔线）
- 2026-11-29 · v2（时间输入去时钟图标，App exclusions 规则合为一行）
- 2026-11-29 · v1（Schedule 信息架构与设置页间距统一）

## Five-cell brief

1. **Audience** — Fermata desktop users configuring break rhythms and exceptions in a native macOS settings window.
2. **Direction** — Quiet, precise native settings. Paper-and-ink surfaces, fine separators, vermilion for active controls. Not a dashboard, not a card stack.
3. **Type** — 22/28 page title, 13/19 setting and section labels, 12/17 secondary labels, 11/16 helper copy, 10/14 compact labels.
4. **Color** — Existing Fermata roles: light ground `#F6F4ED`, dark ground `#121513`; accents `#B8432F` / `#F0836C`; selection `#F6D9D2` / `#5C2418`. Dark is mapped separately.
5. **Memory point** — One Exceptions group contains Skip periods and App exclusions as clear child sections, with one shared top-level separator.

## Layout contract

- Settings rows: 44px minimum height, 18px label/control gap, 2px label/description gap.
- Section start: 18px top margin, 12px inner padding, one 1px separator.
- General subrows align to the same left edge as their parent labels; no extra indent.
- Skip period: controls on the first line, helper copy on a full-width second line.
- Weekday controls: 24×24 visual target with 6px gaps.
- App exclusions move from General into Schedule after Skip periods.
- Time fields are explicit picker buttons showing `HH:MM` plus a clock icon; the implementation uses native `ui.TimeInput`.
- Add actions use the same 32px plus-icon button in both child sections; remove actions use the same 32px trash icon in both.
- The app picker shows the real application icon; the implementation uses `mygo.Shell.FileIcon(app.Path, 18)` with a generic fallback.
- App exclusion rules use one compact row at 800px: installed-app picker, manual process/bundle ID field, a three-state Pause/Resume/Off segmented control, and the shared trash icon. The separate Active switch is removed; Off is the disabled state.
- The app picker uses `mygo.Shell.InstalledApps()` on macOS, Windows, and Linux. Store the platform app ID/path plus a resolved process needle; keep manual entry as fallback when enumeration is unavailable.
- The last App exclusion rule has no bottom border. The Summary section is removed entirely because the two rhythm columns already show the same information.

## M3 → MyGo mapping

| M3 role / pattern | Project token | MyGo expression |
|---|---|---|
| `onSurface` | `t.Text` | primary labels and values |
| `onSurfaceVariant` | `t.TextMuted` | helper copy and secondary labels |
| `outlineVariant` | `t.Border` | 1px row and section separators |
| `primary` | `t.Accent` | active switches, selected text, actions |
| `secondaryContainer` | `t.Selection` | selected segmented and weekday states |
| Settings list row | `minRow = 44` | shared `row` / `columnRow` geometry |
| Section header | 18 / 12 spacing | shared top border and padding |

## Project exceptions

- The two-column rhythm area keeps a 10px internal gap to preserve the 132px stepper lane at the 800px window width.
- Native MyGo controls remain native; the canvas only proposes layout and semantic color mapping.
- No new motion is introduced.

## Source and borrowing

- Source: `internal/prefs/{rows,general,schedule,appearance,about}.go`, `internal/theme/theme.go`, and the existing Fermata settings artboards.
- Borrowed: sidebar, page hierarchy, row geometry, switches, steppers, separators, rhythm summary chips.
- Changed: General subrow alignment, unified section rhythm, 24px weekday controls, and the Schedule Exceptions grouping.

## Verification

- Open Artifact `check`: 0 problems.
- One Open Artifact snapshot captured both light and dark artboards; no clipping or missing colors observed.
- Contrast: light helper `5.61:1`, light selected text `5.96:1`, dark helper `8.10:1`, dark selected text `5.70:1`, light danger `5.94:1`, dark danger `10.77:1`.
- Selected text uses `AccentHover`-strength vermilion (`#8F3223` / `#F49A84`) on `Selection`; the original light pairing `#B8432F` on `#F6D9D2` was rejected at `4.06:1`.
