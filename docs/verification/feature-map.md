---
verify: go test ./...
drive: make run
---
# 验证地图 · Fermata

每个「用户能碰的东西」一行：入口 → 驱动方式 → 证据。本表登记的是契约 `docs/design/contract.json`
里 `features[]` 的范围（24 条），以及 `noDesign` 里仍需要验证的 8 条。

- `verify:` 是 G4 跑的命令；它与 `make check` 的 test 部分一致（`make check` 另含 fmt-check 与 vet）。
- 截图与录屏只做人眼复核，不作为这里的证据。
- 状态写 `pass` 的，证据必须是一条能重跑的命令加它观察到的结果。

## 有界面的功能点

| F-ID | 用户入口 | 驱动方式 | 证据（可重跑） | 状态 |
| ---- | -------- | -------- | -------------- | ---- |
| F1.1 | 休息窗的标签 | `go test ./internal/breakwin -run TestContractS11` | → PASS，窗口显示 `MINI BREAK` | pass |
| F1.2 | 停延窗口内的唯一出口 | `go test ./internal/breakwin -run TestContractS12` | → PASS，`ActionAt` 返回 Postpone 且无 Skip | pass |
| F1.3 | 30% 之后的出口 | `go test ./internal/breakwin -run TestContractS13` | → PASS，`ActionAt` 返回 Skip | pass |
| F1.4 | 休息窗的阶段（含超时） | `go test ./internal/breakwin -run 'TestBreakWindowManualFinish\|TestContractS14'` | → PASS，`+0:07` 与 Finish | pass |
| F2.1 | 菜单栏菜单（等待） | `go test ./internal/tray -run TestContractS21` | → PASS，Resume 不出现 | pass |
| F2.2 | 菜单栏菜单（暂停/严格） | `go test ./internal/tray -run 'TestContractS22\|TestContractS53'` | → PASS，暂停只剩 Resume，严格无 Quit | pass |
| F2.3 | 状态弹窗 | `go test ./internal/popover -run 'TestContractS31\|TestContractS32'` | → PASS，命名下一次休息且主按钮生效 | pass |
| F2.4 | 弹窗的暂停/严格态 | `go test ./internal/popover -run 'TestStrictShowsNoActionsAndNoFooter\|TestPausedShowsTheReasonBandWithoutARuler'` | → PASS | pass |
| F3.1 | 上一个休息的动作 | `go test ./internal/planner -run 'TestStrictBreak\|TestManualFinish'` | → PASS | pass |
| F3.2 | 暂停原因集合 | `go test ./internal/status -run TestPauseNamesEveryReasonInDisplayOrder` | → PASS | pass |
| F4.1 | 设置 · 通用 | `go test ./internal/prefs -run TestGeneralPage` | → PASS | pass |
| F4.2 | 设置 · 日程 | `go test ./internal/prefs -run 'TestSchedulePage\|TestStrictModeExplainsWhyPostponeIsOff'` | → PASS | pass |
| F4.3 | 设置 · 跳过时段 | `go test ./internal/prefs -run 'TestContractS4\|TestSkipPeriods'` | → PASS，关闭/开启/生效三态 | pass |
| F4.4 | 设置 · 外观 | `go test ./internal/prefs -run 'TestAppearancePage\|TestSoundControlsShareFixedColumn'` | → PASS | pass |
| F4.5 | 设置 · 关于 | `go test ./internal/prefs -run TestAboutPage` | → PASS | pass |
| F4.7 | 设置 · 日程 · 节奏汇总 | `go test ./internal/prefs -run 'TestRhythmText|TestContractS44'` | → PASS（两种/仅短/仅长三种排列） | pass |
| F5.1 | 首次启动窗口 | `go test ./internal/welcome -run 'TestWelcomeShowsTheDecision\|TestWelcomeFitsItsWindow'` | → PASS | pass |

## 不经过界面的入口

`noDesign` 说的是不需要设计稿，不是不需要验证。这些条目仍要有驱动证据。

| F-ID | 入口 | 驱动方式 | 证据 | 状态 |
| ---- | ---- | -------- | ---- | ---- |
| F3.3 | 系统通知 | `go test ./internal/status ./internal/app -run 'TestFormat\|TestHoldDecision'` | → PASS（文案由 status 决定，发不发由 app 的 hold 决定） | pass |
| F4.6 | 写盘失败/损坏提示 | `go test ./internal/settings -run 'TestValidate\|TestSave\|TestLoad'` | → PASS | pass |
| F6.1 | 命令行 | `go test ./internal/cli` | → PASS（命令表与退出码） | pass |
| F6.2 | 单实例转发 | `go test ./internal/cli -run TestParse` | → PASS | pass |
| F6.3 | 配置写盘与迁移 | `go test ./internal/settings ./internal/savedstate` | → PASS | pass |
| F6.4 | 日志轮转 | `go test ./internal/logging` | → PASS | pass |
| F6.5 | 多显示器几何 | `go test ./internal/breakwin -run 'TestCoversDisplay\|TestBreakWindowSurface'` | → PASS | pass |
| F6.6 | 声音资源 | `go test ./internal/settings -run TestValidate` | → PASS（无效声音名回落到 silence / crystal-glass） | pass |
