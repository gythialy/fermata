# 交付台账 · Fermata

> 由 `01` 建，之后每步只改自己那一行。`06` 的 G7 会读这张表：`done` 必须有可重跑命令，
> `N/A` 必须有理由。与本表同步的 §0 在 `docs/product/feature-breakdown.md`。

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | docs/product/feature-breakdown.md | 5 US · 24 F · 5 场景 / 16 步 | `node ~/.config/alma/skills/06-check-parity/scripts/debt.mjs` → 16 steps · test 16 (100%) · id 16 (100%) | 2026-12-05 |
| 02 | done | 路由：mygo + 单画布 + baseline none | — | —（不落文件；理由：stack=mygo、track=ui、不引 M3） | 2026-12-05 |
| 03 | done | docs/design/contract.json | US 5 / 5 · flows 5 / steps 16 | `node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.json` → all checks passed | 2026-12-05 |
| 04 | done | open-artifacts://artifact/art_0mwvnyo953b5878def0cc445f | 28 板 · 6 页 | `node ~/.config/alma/skills/06-check-parity/scripts/parity.mjs --contract docs/design/contract.json` → single canvas 28/28 board(s) bound | 2026-12-05 |
| 05 | done | 代码 + 测试（含补齐 F4.7 节奏汇总栏） | — | `go test ./...` → 全部 ok；`go test ./internal/prefs -run 'TestRhythmText|TestContractS44'` → PASS（三种节奏排列） | 2026-12-05 |
| 06 | done | docs/verification/feature-map.md | 5/5 · 24/24 · 16/16 | `node ~/.config/alma/skills/06-check-parity/scripts/gates.mjs` → G1 G3 G4 G5 pass | 2026-12-05 |
| 07 | blocked | docs/design/visual-qa.md | 6/8 板出帧 · 0 项未通过 · 2 板无渲染面（原生菜单，无渲染面） | `tools/visualqa/compare.sh` → 12 side-by-side；分组间距按设计系统改 32；行高 44 判定实现正确、画布漂移；tray 2 板无渲染面（原生菜单） | 2026-12-05 |
| 08 | done | docs/design/ui-interaction-checklist.md §8–9 | — | `grep -c "Rhythm, not just uniform rows\|When the canvas has no dark board" docs/design/ui-interaction-checklist.md` → 2（两条项目级规则已落） | 2026-12-05 |

## 说明

- `02` 是路由决定，按 `FLOW.md` 不落文件；这里写 `done` 并在 artifact 列写明决定内容，不用 `N/A`。
- `07` 填 `blocked` 而不是 `in-review`：验收本身跑完了，结论是**未通过**（设置页行距与画布节奏不一致），
  且画布缺暗色板。红着不许填 done；等 05 修行距或 01/03 把这条降级为例外，再回到这里。
- `flow` 列在 06 之后是 `US 有流程/总数 · 功能有板或理由/总数 · step 有断言/总数`。
