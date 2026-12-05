# Fermata UI adjustment checklist

- **Date:** 2026-11-29
- **Scope:** Settings, Schedule exceptions, app exclusions, time picker and popover entry
- **Purpose:** Prevent the layout, state and verification regressions found during the v1.2.3 UI refactor

## 1. Layout contract

### Shared geometry

- Repeating controls share one width, height, radius and gap token. Do not tune a single row independently.
- A decorative icon must not change the control's outer geometry. The skip-time trigger stays 88×32; adding a chevron or widening it to 104 px broke the Schedule row.
- Add/remove actions share the same 32×32 target. Weekday controls stay 24×24.
- When a field is hidden, give the remaining primary control the freed space instead of leaving a dead gap.

```go
// Good: the design width is a single contract.
button := ui.ButtonBase(c).Width(88).Height(32)
```

### Alignment and separators

- Child labels and helper copy share the parent label's left edge.
- Adjacent groups have exactly one separator: previous bottom border or next top border, never both.
- The last repeated row has no bottom border when the next group already supplies a top border.
- Verify at the minimum window size, not only at the default 800×720 size.

## 2. Control behavior

### Draft first, commit explicitly

Editors that represent one value must separate draft state from committed state.

- Hour/minute edits, arrows and presets update only the draft.
- The trigger continues to show the committed value.
- `Done` commits and persists.
- Close, Escape or click-outside discards the draft and restores the last valid value.

```go
// Good: the view reads committed state; the popover edits a draft.
ui.Text(c, committed)
if done.Clicked() {
    commit(draft)
}
```

### Do not block intermediate edits

Validation must not make a valid value unreachable.

- A skip period may temporarily have equal start/end values while stepping through the clock.
- Validate equality on `Done`, not after every arrow click.
- Keep the last valid value so cancel always has a recovery point.

### Rapid repeated input

- Use explicit `OnClick` handlers for actions that mutate persistent state.
- Avoid combining repeated `Clicked()` queries with state changes that rebuild the same controls in one frame.
- Add a rapid alternating-click regression test for composite controls.

```go
button.OnClick(func() {
    state.active = "hour"
    state.open = !state.open
})
```

### Disabled rows need an escape hatch

When a rule is Off:

- Disable app selection, process input and delete.
- Hide inactive validation errors.
- Keep Pause/Resume/Off enabled so the user can recover.
- Never disable the only control that can leave the disabled state.

## 3. Dynamic content and async resolution

### App exclusion process field

An installed app is identified by `AppID` and `AppPath`; the process field is only a fallback.

| Resolution state | Process field | Behavior |
|---|---|---|
| Pending | Hidden | Avoid showing an empty required field |
| Ready | Hidden | Selected app is sufficient |
| Failed | Shown | Explain that manual process entry is required |
| Historical unresolved rule | Shown | Existing config remains recoverable |
| Manual rule without AppPath | Shown | Primary input path |

- Selecting a new app clears old process data and starts a new resolution.
- Stale async results must be rejected by generation and app identity.
- Failure must be visible and recoverable; success must not leave an empty field behind.

### Cross-platform rules

- macOS resolves `CFBundleExecutable`.
- Linux resolves desktop `Exec=` tokens.
- Windows resolves executable paths, shortcuts and `tasklist` image names.
- Do not hide app exclusions on Windows after process listing is supported.
- Keep manual process entry available on every platform.

## 4. MyGo frame rules

- The view function builds UI; it does not own state.
- Never retain `ui.Element` or constructor parts across frames.
- Bind editable values to persistent model fields or persistent drafts, not locals recreated each frame.
- Slow I/O belongs in goroutines. Start it from handlers or a guarded tail after children are built, not inside row loops.
- Return to the UI thread with `Window.Update`; reject obsolete results before mutating settings.
- Use stable keys for controls whose focus or state must survive rebuilds.
- Large numeric inputs need both geometry checks and rendered-ink centering checks. Font side bearings can require a small optical padding adjustment.

## 5. Design delivery

- Every visual redesign is delivered through Open Artifact.
- Light and dark boards share IA, geometry and states but use separate role mappings.
- Resolve OA comments before implementation.
- Run OA check and take one snapshot per board; record clipping, missing colors and contrast evidence.
- Do not commit OA runtime state: `.artifact*`, `_agent/`, `history/`, sharing data and logs stay ignored.

## 6. Verification gate

Run before handoff:

```sh
make check
go test -race ./internal/prefs
go tool mygo vet .
go tool mygo i18n check
make e2e
make screenshots
git diff --check
```

Required regression coverage:

- Control width, height, left edge and right edge assertions.
- Separator count and duplicate-border assertions.
- Minimum supported window size.
- Direct input, invalid input, cancel and Done confirmation.
- Rapid alternating clicks.
- Disabled-row behavior and state-control recovery.
- Async pending, ready, failed and stale-result paths.
- English and Chinese screenshots.
- Light and dark popover screenshots.
- Windows/Linux cross-builds for platform-specific process code.

A headless test proves text, geometry, focus and handler delivery. It does not prove GPU rendering, native dialogs or tray interaction; label those as device QA.

## 7. Release and PR hygiene

- Back up the installed app before replacement and verify the installed/build binary hashes match.
- Keep unrelated user changes out of the commit.
- Use `gh stack`; link commits and PRs to the relevant issue.
- Do not merge, tag or release without explicit authorization.

## Regression map

| Problem found | Guard that prevents recurrence |
|---|---|
| Sounds controls had different right edges | Shared control-column geometry test |
| Time trigger widened and shifted the row | Fixed 88×32 trigger geometry test |
| Duplicate separators appeared between groups | Separator count and last-row border tests |
| Hour/minute rapid clicks stalled | 20-round alternating-click test |
| Numbers were not optically centered | Rendered-ink center assertion |
| Draft changed the trigger before Done | Committed-value display assertion |
| Equal times made the next hour unreachable | Validate on Done, not on every step |
| Off disabled the only recovery control | State selector remains enabled test |
| Selected app showed an empty process field | Pending/ready/failed visibility matrix |
| E2E missed real interaction paths | Interaction-level e2e cases, not only page titles |

## 8. Rhythm, not just uniform rows

Equal row heights prove consistency; they do not prove rhythm. A design that
separates "rows inside a group" from "one group to the next" with two different
gaps cannot be checked by asserting that every row is `44` tall.

- Rows inside a group share one step; groups get a visibly larger step. If every
  gap on the page is the same number, the groups have collapsed into a list.
- Verify rhythm by measuring separator positions, not by reading a constant.
  `contract.json` carries `minRow`; the board carries its own `min-height`. When
  they disagree (2026-12-05: board `42`, contract `44`), that is token drift and
  belongs in `03`, not a rendering accident.
- Count separators per group, not per page: the board draws one for Strict mode,
  one for Break health, one under "Skip periods", and one per saved period. A
  single 171 pt block where the board has four rules is a rhythm failure.
- A page whose content is taller than its window is not a failure; confirm it
  scrolls by rendering the page tall before reporting anything missing.

## 9. When the canvas has no dark board

- Missing dark boards are **design debt**, not an implementation defect. Log it
  as debt with the boards that need one; do not "fix" the implementation to
  match a light-only canvas, and do not claim light/dark parity.
- The break window is intentionally theme-independent: its field comes from
  `breakWindow.field`, and only the mark flips by the field's luminance. That is
  a design decision, not a missing dark mode — say so instead of filing it as a
  failure.
- An acceptance report without a dark board must state that its dark frames show
  the implementation only and do not constitute design parity.

## Regression map additions

| Problem found | Guard that prevents recurrence |
|---|---|
| Schedule page lost its rhythm summary (`25 min mini · 5th long 15 min`) | Board-to-frame comparison per step board (07), not only heading checks |
| Fixture state differed from the board (1 period vs 2) | Evidence fixtures are configured to the board's state before comparing |
| Board (1x) and frame (2x) spacings divided by the same factor | Each side scaled by its own factor before measuring |
