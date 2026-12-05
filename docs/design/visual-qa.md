# 07 · 视觉验收 · 2026-12-05

对契约 `docs/design/contract.json` 的 5 条流程 / 16 步做一次完整视觉验收。
只读验收：这里只有结论与证据，没有补丁。

**证据帧不入库**（`.gitignore` 忽略 `docs/design/evidence/`）：它们可以重跑，命令见下。
本文件是结论与口径，帧是随时可再生的产物。

## 怎么重跑

```bash
# 实现侧：真实视图，ui.Tester 2x，亮/暗各一帧
go test -tags visualqa -run TestImplementation ./tools/visualqa

# 画布侧 + 并排对比（canvas | implementation）
tools/visualqa/compare.sh
```

- 实现帧来自各包在 `visualqa` 构建标签下的导出（`internal/{breakwin,prefs,popover}/visualqa_export.go`），
  渲染的是产品代码本身，不是重画的模型。这些文件不参与正常构建。
- 画布帧来自**同一份画布** `artifacts/fermata-ui-ux-design/project/`（`artboards[].file`），
  用 headless Chrome 按 `artboards[].size` 截图（Playwright 缓存里的 `chrome-headless-shell`）。
- 两侧都用契约里声明的尺寸（2x 渲染），不做像素 diff。
- 输出的帧落在 `docs/design/evidence/2026-12-05/`：`impl/`、`canvas/`、`side-by-side/`，外加 `frames.json` 清单。

## 覆盖面与缺口（如实）

| 项 | 结果 |
| -- | ---- |
| 步骤板总数 | 8 |
| 出帧（亮+暗） | **6 板 × 2 = 12 帧** |
| 未出帧 | **2 板**：`tray`（`system/Tray.dc.html`）、`system-states`（`system/SystemStates.dc.html`） |

**为什么 tray 那两块不出帧**：菜单栏菜单是原生 `mygo.Menu`，没有渲染面。能画出来的只有一张“菜单大概长这样”的
示意图，那比承认缺口更糟。它的**项目集合**由 `internal/tray` 的测试断言（06 的 L0：哪个状态显示哪些项）；
它的**观感**（字号、行距、图标）只能在真机菜单栏上看一眼，本次未做，留给下一次人工验收。

## 暗色的现状

- token 有两套，对比度最差 **5.41:1**（`onAccent/accent` light），
  其余 `onSurface/surface` 16.79、`onSurfaceMuted/surface` 5.91、`onBanner/bannerSurface` 9.53，两套主题分别验过。
- 设置页暗色是**独立设计**，不是反相：底、面、描边各自换值。
- **休息窗在明暗之间几乎一样**：这是设计意图 —— 休息场由 `breakWindow.field` 决定（默认 pine），与 app 主题解耦；
  只有月亮/火花取 `theme.Mark(bg)` 按场地亮度切换。所以它不是“暗色没做”，但也不能写成“暗色与外框对等”。
- **画布没有暗色板**：28 块板全部是浅色场。因此暗色对比图是**画布浅色板 vs 实现暗色**，
  只用于看实现的暗色本身是否成立，**不构成设计对等证据**。这条记为设计债（见 §8）。

## 结论

### 通过

| 检查 | 结论 | 依据 |
| ---- | ---- | ---- |
| 层级 | 通过 · both | 休息窗 3 秒内可指出主体（建议句）与下一步（唯一出口）；设置页标题/分组/行三层清晰 |
| 字阶 | 通过 · both | 11 / 13 / 22 / 42 / 50pt，未出现 13/17 这类「没决定」的值 |
| 对比度 | 通过 · both | 契约 9 对 × 2 主题，最差 5.41:1 |
| 点按区 | 通过 · both | 步进器 32pt 高、弹窗主按钮 ≥32pt；44pt 移动端阈值不适用于 macOS |
| 边界 | 通过 · both | 无裁切、无横向滚动；800×720 最小窗口下标题与最后一行都在框内 |
| 流程一致 | 通过 · both | 6 块板逐个比对：同一状态、同一处可观察结果（出口文案、状态标题、跳过时段三态文案、节奏汇总） |
| 平台语言 | 通过 · both | 是 MyGo 原生控件与原生菜单，不是套框网页 |
| 状态可区分 | 通过 · both | 禁用态靠不透明度+禁用控件，不只靠颜色；开关的 on/off 有位置差 |
| 设置页对齐（跨项目硬规则） | 通过 · both | 子行与父标签同左边缘；相邻分组只有一条分隔线 |

### 未通过 → 已修（本轮）

**分组间距 18 vs 设计系统的 32** — 已修

- 不是画布说的，是 `docs/design-system.md` §5.3 明写的：*"a full-width row plus a 1 px separator;
  **32 between groups**"*，§3.3 也有"base unit 4; layout prefers multiples of 8"。
- 实现是 `section()` 的 `Margin(18, …)`，且 `TestScheduleSectionsUseOneSeparatorAndConsistentSpacing`
  把这个错值断言成"want 18"，所以漂移被测试锁死了。
- 已改成 `sectionGap = 32`，断言同步改 32。实测分隔线间距：77 / 82 / 89pt（含标题块），
  组与组之间符合 8 的倍数。

**行高 44 vs 画布 42 —— 判定实现正确，画布漂移** — 不改代码

- 设计系统 §3.3 写死 *"rows 44 (50–56 with a description); compact rows 38"*，实现 `MinRowHeight = 44` 是对的。
- 画布的 `.row{min-height:42px}` 偏离了设计系统。要改的是画布（`04`），不是代码（`05`）—— 上一版报告把它归错地方了。

**分隔线条数"4 vs 6" —— 上一版判断有误，撤回**

- 用窄列扫描时漏掉了跳过时段的两条 `skip-row` 底边线，误判成实现少画两条。
- 全宽扫描后：画布 11 条、实现 11 条（另有一条是内容被窗口裁在底部时的边缘，不是分隔线）。
- 这条是我的测量错误，不是产品缺陷。

**节奏汇总的文案规格：设计系统与画布互相矛盾** — 记录，待你定

- `docs/design-system.md` §5.3 写的是 `5 min every 25 min · 15 min every 5th break`，
  chip 是 `MINI 5m ×4`（四枚）+ `LONG 15m`。
- 画布 `.summary` 写的是 `25 分钟短休 5 分钟 · 第 5 次长休 15 分钟`，chip 是 `短 5m ×4` + `长 15m`。
- 本次按**画布**实现（你批准的"按画布比对"口径）。两份规格需要对齐，否则下一个人还会照文档改回去。

### 已关闭

**日程页「节奏汇总」栏** — 复查通过，`both`

第一版判它未通过（画布有 `.summary`，实现没有）。已补齐：

- `internal/prefs/summary.go`：`rhythmRow` 画一行文案 + 两个 chip，中间一个淡分隔点；`rhythmText` 是纯函数。
- 三种排列各有断言：两种都有、仅短休、仅长休。
- 契约新增 `F4.7` 与 `S4.4`（`observable` → `SettingsRhythmSummary`，`test` → `TestContractS44RhythmSummaryStatesTheWhole`）。
- 逐字比对：画布「25 分钟短休 5 分钟 · 第 5 次长休 15 分钟」/`短 5m ×4`/`长 15m`；
  实现「25 min mini breaks of 5 min · every 5th break runs long for 15 min」/`5m ×4`/`15m long`。
- 连带问题：新中文键用到的「第」不在打包的 Noto Serif SC 子集里，`internal/fonts` 的覆盖测试直接报红。
  已用 `tools/fonts/subset.py` 重建两个中文子集（拉丁字体未动）。

### 说明（不是缺陷）

- **休息窗暗色与设计稿不同构** — 画布只有浅色场；实现是场地色 + 主题无关的月亮/火花。设计意图成立，但没有暗色稿可对照。
- **画布里窗口浮在背景上，实现是满窗** — `break/Mini.dc.html` 画的是 1224×765 的窗浮在 `#D6D3C9` 背景上；
  实现是满屏、`fillScreen=false` 时圆角 20pt。这是画布的展示方式与实现的运行方式不同，不是缺陷，但别当成 1:1 叠图。
- **tray 菜单未出帧** — 见上。需要在真机上人工确认一次（菜单项字号、行距、图标模板色），并把结论补进本文件。

## 取证过程中修正的三处自身错误

记下来，免得下次重犯：

1. **缩放**：画布帧是 1x，实现帧是 2x。第一版把两边的间距都除以 2，得出「22.5pt 行距」的假结论。
   现在两侧各自按自己的缩放换算后再比。
2. **fixture 与板不同态**：第一版只配了 1 个跳过时段，板上有 2 个，于是把「少了一个时段」误读成实现的缺陷。
   现在 `prefsOptions` 按板的状态配：22:00–08:00 周一至五 + 12:00–13:00 每天。
3. **把「未出帧」当「未实现」**：折叠线以下的内容要渲染高了再看。800×1400 的 `tall/` 帧就是为这件事加的。

## 证据索引

| 板 | 步骤 | 并排图 |
| -- | ---- | ------ |
| `break-mini` | S1.1, S1.2 | `side-by-side/break-mini-{light,dark}.png` |
| `break-states` | S1.3, S1.4, S5.1, S5.2 | `side-by-side/break-states-{light,dark}.png` |
| `popover-waiting` | S3.1 | `side-by-side/popover-waiting-{light,dark}.png` |
| `popover-states` | S3.2 | `side-by-side/popover-states-{light,dark}.png` |
| `settings-skip-off` | S4.1 | `side-by-side/settings-skip-off-{light,dark}.png` |
| `settings-skip-on` | S4.2–S4.4 | `side-by-side/settings-skip-on-{light,dark}.png` |
| `tray` / `system-states` | S2.1–S2.3, S5.3 | 未出帧（原生菜单） |

另有 `tall/settings-schedule-tall.png`：同一页在 800×1400 下的完整渲染，用来区分「在折叠线以下」与「不存在」。
它是取证辅助，不是证据帧。
