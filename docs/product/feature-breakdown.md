# Fermata feature breakdown

> 本片（2026-12-05）的目的不是重写 Fermata，而是把它已经作为 v1.2.5 发布的行为，
> 落成一份机器可校验的契约：功能点有画布位置、场景有步骤、每一步有断言。
> 行为真源仍是 `docs/functional-spec.md`；本文件只做拆解与追溯，不改行为。

## 0. Flow ledger

```text
track: ui
stack: mygo
stackSkills: mygo-usage, mygo-components, mygo-motion
baseline: none
```

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | docs/product/feature-breakdown.md | 5 US · 24 F · 5 场景 / 16 步 | — | 2026-12-05 |
| 02 | done | 路由决定：mygo + 单画布 + 无 M3 | — | — | 2026-12-05 |
| 03 | done | docs/design/contract.json | US 5 / 5 · flows 5 / steps 16 | `node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify` → all checks passed | 2026-12-05 |
| 04 | done | open-artifacts://artifact/art_0mwvnyo953b5878def0cc445f | 28 板 · 6 页 | 复用既有画布，不新增板 | 2026-12-05 |
| 05 | done | 代码 + 测试 | — | `go build ./... && go test ./...` → 全绿 | 2026-12-05 |
| 06 | done | docs/verification/feature-map.md | 5/5 · 24/24 · 16/16 | `gates.mjs` → all gates passed | 2026-12-05 |
| 07 | in-review | OA verify 页 | — | 暗/亮截图并排待补 | — |
| 08 | pending | MEMORY.md 或 docs/design/ | — | — | — |

## 1. User stories and scenarios

### 1.1 User stories

| US-ID | Role | Wants | So that | Priority | Scenario |
| ----- | ---- | ----- | ------- | -------- | -------- |
| US1 | 长时间伏案的人 | 到点被一个全屏的休息窗打断，且只能做一个动作 | 不必在被打断时还要判断该点哪个按钮 | MVP | S1 |
| US2 | 正在开会的人 | 从菜单栏一键暂停，并在暂停期间看到只有 Resume | 不必进设置、也不会误点到 Skip to 这种会立刻弹窗的动作 | MVP | S2 |
| US3 | 想立刻休息的人 | 从状态弹窗看到下一次是什么、还有多久，并能马上开始 | 不用等排期到点 | MVP | S3 |
| US4 | 有固定午休/会议时段的人 | 在这些时段自动不弹休息窗，并能看到现在是否正在跳过 | 不靠手动暂停记时间 | P1 | S4 |
| US5 | 一个项目期内不能被打断的人 | 开启严格模式后没有任何出口 | 休息真的无法被跳过 | P1 | S5 |

本片 MVP 是 **US1 + US2 + US3**；US4、US5 是同片内的 P1，已实现且有断言，但若时间只够一条，先保 MVP。

### 1.2 Scenarios

| S-ID | US-ID | Job to be done | Success criterion | Steps |
| ---- | ----- | -------------- | ----------------- | ----- |
| S1 | US1 | 到点开始一次短休息并结束它 | 出口随 30% 停延窗口从 Postpone 换成 Skip，且按下去动作真的发生 | S1.1 … S1.4 |
| S2 | US2 | 暂停、恢复两次打开菜单 | 两个状态下可见项不同，Resume 只在暂停时出现 | S2.1 … S2.3 |
| S3 | US3 | 打开弹窗并立刻开始休息 | 弹窗说清下一次休息，主按钮只触发主动作 | S3.1 … S3.2 |
| S4 | US4 | 开启跳过时段并判断它现在是否生效 | 关闭 / 开启 / 生效三态各有可观察文案，控件随总开关启用 | S4.1 … S4.3 |
| S5 | US5 | 严格休息期间找一个出口 | 窗口与菜单都没有出口 | S5.1 … S5.3 |

### 1.3 Scenario steps

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S1.1 | 等待中的倒计时走到 0 | idle | `MINI BREAK` 标签出现 | 无显示器时只记日志，不重试（F6.5） |
| S1.2 | 休息刚开始 | breaking | 只有 `Postpone`，没有 `Skip` | 严格模式下两者都不出现（S5） |
| S1.3 | 过了 30% 停延窗口 | breaking | 换成 `Skip` | 停延次数用尽也直接换 Skip |
| S1.4 | 点 `Skip` | breaking | 窗口关闭，菜单回到等待态 | 严格模式下按不到 |
| S2.1 | 打开菜单栏菜单 | idle | `Resume` 不可见 | — |
| S2.2 | Pause → 30 minutes | paused | `Resume` 可见，`Pause`/`Skip to`/`Reset` 不可见 | 定时到点会自己恢复 |
| S2.3 | 点 `Resume` | idle | `Resume` 又不可见，`Pause` 可见 | 其他暂停原因还在时仍停在暂停 |
| S3.1 | 点菜单栏图标 | idle | 弹窗标题是 `NEXT MINI BREAK` | 严格模式下没有底部动作区 |
| S3.2 | 点主按钮 | breaking | 只跑主动作，次动作不跑 | — |
| S4.1 | 总开关关闭时看日程页 | skipPeriod | `Skip periods are off` | — |
| S4.2 | 打开总开关 | skipPeriod | 时段控件从禁用变可用，已存时段不丢 | 超过 4 条时 Add 保持禁用 |
| S4.3 | 当前时间落在时段内 | skipPeriod | `Skipping now · until 10:00` | 跨夜时段按起始日归属 |

## 2. Atomic features

### F1 休息窗 [MVP]
- Story: US1
- 见 F1.1–F1.4；`Story: US1`。

#### F1.1 到点显示休息窗 [MVP]
- Story: US1
- Input/trigger: `breakAt` 到点，或 CLI `mini`/`long`
- Behavior: 生成快照（startAt/duration/kind/strict/postpone），播开始提示音，按显示器开窗
- Output/state: 每块目标屏幕一个休息窗，左上标签为 `MINI BREAK` / `LONG BREAK`
- Acceptance: given 等待中 when 到点 then 窗口出现且标签正确
- Depends on: 排期（planner）
- Non-happy paths: 无显示器 → 记日志、`n++`、重排；error

#### F1.2 停延窗口内只有 Postpone [MVP]
- Story: US1
- Acceptance: given 已过时长的 0–30% when 渲染出口 then `ActionAt` = Postpone 且不存在 Skip
- Non-happy paths: 停延关闭 → 直接 Skip；strict → 无出口

#### F1.3 超过 30% 换成 Skip [MVP]
- Story: US1
- Acceptance: given elapsed > 30% when 渲染出口 then `ActionAt` = Skip

#### F1.4 手动收尾阶段 [MVP]
- Story: US1
- Acceptance: given manualFinish 且倒计时归零 when 渲染 then 显示 `+0:07` 与 Finish
- Non-happy paths: 严格 + manualFinish → 只剩 Finish

### F2 菜单栏 [MVP]
- Story: US2, US3

#### F2.1 等待态的菜单 [MVP]
- Story: US2 — 状态行、Skip to、Pause、Reset、Settings、Quit 可见；Resume 不可见

#### F2.2 暂停态与严格态的菜单 [MVP]
- Story: US2 — 手动暂停只剩 Resume/Settings/Quit；严格只剩状态行

#### F2.3 状态弹窗 [MVP]
- Story: US3 — 标题命名下一次休息，主按钮立即开始，底部分别是 Settings

#### F2.4 弹窗的暂停/严格态 [P1]
- Story: US3 — 暂停显示原因条、无进度尺；严格无动作区与页脚

### F3 状态文案与系统反馈 [P1]
- Story: US2, US5

#### F3.1 上一次休息的结果 [P1]
- Story: US5 — 严格休息不可跳过；错误提示交给系统通知
- Non-happy paths: 通知被系统禁用 → 仍照常开始休息

#### F3.2 暂停原因集合 [P1]
- Story: US2 — 多个原因同时成立时按显示顺序列出，恢复条件是最后一个消失

#### F3.3 系统通知 [P1]
- Story: US2 — 预告与恢复通知由 status 决定文案、由 app 决定时机

### F4 设置 [P1]
- Story: US2, US4

#### F4.1 通用页 [P1] — 登录启动、语言、菜单栏样式、空闲、全屏、锁屏
#### F4.2 日程页 [P1] — 两种休息的时长/间隔/预告/停延/严格/手动收尾
#### F4.3 跳过时段 [P1] — 总开关 + 最多 4 条时段，三态文案
#### F4.4 外观页 [P1] — 主题、休息场、透明度、声音与音量
#### F4.5 关于页 [P1] — 版本、链接、恢复默认
#### F4.6 写盘失败与配置损坏 [P1] — 复用 banner，不单独出界面
#### F4.7 节奏汇总 [P1]
- Story: US4 — 日程页底部一行讲清当前节奏（短休间隔/时长、第几次长休、长休时长），附两个 chip；
  三种排列（两种都开 / 仅短 / 仅长）各有文案，不靠 10 个步进器脑内相加
- Acceptance: given 默认设置 when 看日程页 then 出现「25 分钟短休 5 分钟 · 第 5 次长休 15 分钟」与两个 chip

### F5 首次启动 [P1]
- Story: US1
- F5.1 欢迎窗：默认节奏、语言、登录启动、Start / Open Settings

### F6 非界面能力（不进本片设计） [P1]
- F6.1 CLI 命令与退出码；F6.2 单实例转发；F6.3 配置原子写与迁移；F6.4 日志轮转；F6.5 多显示器枚举；F6.6 声音资源枚举

## 3. UI handoff → 02-plan-route

| US-ID | S-ID / Step | Screen | Board (画布文件) | Feature IDs | States to cover |
| ----- | ----------- | ------ | ---------------- | ----------- | --------------- |
| US1 | S1.1–S1.2 | 休息窗 | `break/Mini.dc.html` | F1.1, F1.2 | breaking |
| US1 | S1.3–S1.4 | 休息窗 | `break/States.dc.html` | F1.3, F1.4 | breaking / manualAwait |
| US1 | S5.1–S5.2 | 休息窗（严格） | `break/States.dc.html` | F1.1, F1.4 | strict |
| US2 | S2.1 | 菜单栏 | `system/Tray.dc.html` | F2.1 | idle |
| US2 | S2.2–S2.3 | 菜单栏 | `system/SystemStates.dc.html` | F2.2 | paused |
| US5 | S5.3 | 菜单栏（严格） | `system/SystemStates.dc.html` | F2.2, F3.1 | strict |
| US3 | S3.1 | 状态弹窗 | `popover/Popover.dc.html` | F2.3 | idle |
| US3 | S3.2 | 状态弹窗 | `popover/PopoverStates.dc.html` | F2.3, F2.4 | breaking / paused |
| US4 | S4.1 | 设置 · 日程 | `settings/SkipPeriodsOff.dc.html` | F4.3 | disabled |
| US4 | S4.2–S4.4 | 设置 · 日程 | `settings/SkipPeriods.dc.html` | F4.3, F4.7 | default |
| US2 | — | 设置 · 通用 / 日程 / 外观 / 关于 | `settings/General.dc.html`、`Schedule.dc.html`、`Appearance.dc.html`、`About.dc.html` | F4.1, F4.2, F4.4, F4.5 | default |
| US1 | — | 首次启动 | `onboarding/Welcome.dc.html` | F5.1 | default |

### 3.1 No design

| F-ID | 为什么没有界面 |
| ---- | -------------- |
| F3.3 | macOS 原生通知横幅由系统绘制 |
| F4.6 | 复用既有 banner 组件 |
| F6.1 | CLI 参数与退出码契约 |
| F6.2 | 单实例转发只打印一行 |
| F6.3 | 配置原子写与迁移 |
| F6.4 | 日志轮转 |
| F6.5 | 多显示器枚举 |
| F6.6 | 声音资源枚举 |

## 4. Code handoff → 05-make-implement

| Module/entity | Feature IDs | Interface boundary | Acceptance source | Priority |
| ------------- | ----------- | ------------------ | ----------------- | -------- |
| `internal/planner` | F1.1–F1.4, F3.1, F3.2 | `Advance` / `Defer` / `BreakSpec` | `planner_test.go` | MVP |
| `internal/breakwin` | F1.1–F1.4 | `Manager.ActionAt` / `view` | `contract_flow_test.go` | MVP |
| `internal/tray` | F2.1, F2.2 | `Snapshot` → menu | `contract_flow_test.go` | MVP |
| `internal/popover` | F2.3, F2.4 | `Options` → `Show` | `contract_flow_test.go` | MVP |
| `internal/status` | F3.1, F3.2 | `Format` / Messages | `status_test.go` | P1 |
| `internal/prefs` | F4.1–F4.5 | `Window.view` | `contract_flow_test.go` | P1 |
| `internal/theme` | 全部 | token 符号 | `contract_gen_test.go` | MVP |
| `internal/cli` | F6.1, F6.2 | `Parse` | `cli_test.go` | P1 |

## 5. Traceability

| US-ID | F-ID | S-ID / Step | Screen | Component | Test | PR/task |
| ----- | ---- | ----------- | ------ | --------- | ---- | ------- |
| US1 | F1.1 | S1.1 | 休息窗 | `breakwin.view` | `TestContractS11BreakStartsWithItsLabel` | 本片 |
| US1 | F1.2 | S1.2 | 休息窗 | `Manager.ActionAt` | `TestContractS12PostponeIsTheOnlyExitAtFirst` | 本片 |
| US1 | F1.3 | S1.3 | 休息窗 | `Manager.ActionAt` | `TestContractS13SkipReplacesPostponeAfterTheWindow` | 本片 |
| US1 | F1.3 | S1.4 | 休息窗 | `Manager.ActionAt` | `TestContractS14SkipClosesTheWindow` | 本片 |
| US2 | F2.1 | S2.1 | 菜单栏 | `tray.applyItems` | `TestContractS21MenuHidesResumeWhileWaiting` | 本片 |
| US2 | F2.2 | S2.2 | 菜单栏 | `tray.applyItems` | `TestContractS22PausedMenuOffersResume` | 本片 |
| US2 | F2.1 | S2.3 | 菜单栏 | `tray.applyItems` | `TestContractS23ResumeReturnsToWaiting` | 本片 |
| US3 | F2.3 | S3.1 | 弹窗 | `popover.Show` | `TestContractS31PopoverNamesTheNextBreak` | 本片 |
| US3 | F2.3 | S3.2 | 弹窗 | `popover.actions` | `TestContractS32PrimaryActionStartsABreak` | 本片 |
| US4 | F4.3 | S4.1 | 设置 | `prefs.schedule` | `TestContractS41OffStateExplainsItself` | 本片 |
| US4 | F4.3 | S4.2 | 设置 | `prefs.schedule` | `TestContractS42PeriodControlsComeBackWithTheMaster` | 本片 |
| US4 | F4.3 | S4.3 | 设置 | `prefs.schedule` | `TestContractS43ActivePeriodSaysSo` | 本片 |
| US4 | F4.7 | S4.4 | 设置 | `prefs.rhythmRow` | `TestContractS44RhythmSummaryStatesTheWhole` | 本片 |
| US5 | F1.1 | S5.1 | 休息窗 | `breakwin.view` | `TestContractS51StrictBreakNamesItself` | 本片 |
| US5 | F1.4 | S5.2 | 休息窗 | `Manager.ActionAt` | `TestContractS52StrictBreakOffersNoExit` | 本片 |
| US5 | F2.2 | S5.3 | 菜单栏 | `tray.applyItems` | `TestContractS53StrictMenuHidesQuit` | 本片 |

## Open questions

- F5.1（首次启动）有画布但不在本片的 5 条 US 里：等下一个切片再给它一条自己的 story 与流程，现在不硬塞。
- 亮/暗成对：本契约的 token 已有两套（对比度最差 5.41:1），但画布的板都是浅色场；07 先用实现截图并排，等下一次改设计再补暗色板。
