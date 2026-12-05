# Landing page · 2026-12-05 重设计

> 一片单独的交付，和 app 本体（`contract.json` · `flow.md`）分开记账：
> 站点是手写静态页，它的契约是 `docs/design/contract.landing.json`，
> 门是 `tools/landing/verify.mjs`。两者互不覆盖。

## 0. Flow ledger

```text
track: ui
stack: web
stackSkills: modern-web-guidance
baseline: none
canvas: open-artifacts://artifact/art_0mxalgyts4c8f462417cbed74
view:   http://127.0.0.1:4800/a/art_0mxalgyts4c8f462417cbed74
```

> `canvas:` 是 Open Artifact 自己的身份（脚本、契约、adopt 都认它）；
> `view:` 是在浏览器里打开的那个地址，端口取 `cli.mjs status` 的守护进程端口
> ——它在 4800 之外也会出现（实测内嵌运行时用 57800），所以别把它当常量抄进代码。

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | 本文件 §1–§3 | 4 US · 9 F · 4 场景 / 8 步 | — | 2026-12-05 |
| 02 | done | 路由：web + 单画布 + 无 M3/HIG | — | —（不落文件；理由：手写 HTML/CSS，`baseline: none`） | 2026-12-05 |
| 03 | done | docs/design/contract.landing.json | US 4 / 4 · flows 4 / steps 8 | `node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.landing.json` → all checks passed | 2026-12-05 |
| 04 | done | open-artifacts://artifact/art_0mxalgyts4c8f462417cbed74 | 7 板 · 2 页 | `node ~/.agents/open-artifacts/runtime/0.18.0/vendor/artifact-types/design/scripts/cli.mjs check artifacts/fermata-landing-2026-12-重设计` → OK: 9 file(s), no findings | 2026-12-05 |
| 05 | done | docs/index.html · docs/zh/index.html · docs/styles.css · docs/app.js | — | `make landing` → 两页生成；`make screenshots` → 两种语言各 9 张图重出 | 2026-12-05 |
| 06 | done | tools/landing/{build,verify,lint-copy}.mjs | 4/4 · 9/9 · 8/8 | `PLAYWRIGHT_DIR=… make landing-check` → 58/58；`parity.mjs --contract docs/design/contract.landing.json` → all checks passed | 2026-12-05 |
| 07 | done | docs/design/evidence/landing/ | 6 帧（EN/ZH × 亮/暗 + 320 + 768） | `PLAYWRIGHT_DIR=… node tools/landing/verify.mjs --shots docs/design/evidence/landing` → 6 PNG | 2026-12-05 |
| 08 | done | 本文件 §5 与 `docs/design-system.md` §8.1 追加 | — | 见 §5：三条项目级规则 | 2026-12-05 |

## 1. User stories

| US | 角色 | 想要什么 | 为了什么 | 优先级 | 场景 |
| -- | ---- | -------- | -------- | ------ | ---- |
| US1 | 第一次听说这个应用的人 | 三十秒内看懂它做什么、值不值得装 | 不必先读 README 或试用 | MVP | S1 |
| US2 | 已经决定要装的人 | 一眼找到自己这台机器能用的包 | 不必在 releases 页里翻资产列表 | MVP | S2 |
| US3 | 还在犹豫的人 | 装之前就看到一次休息长什么样 | 判断"会不会太吵" | MVP | S3 |
| US4 | 中文用户 / 深色模式用户 | 换语言或换主题后还停在原处 | 不必重新找位置 | P1 | S4 |

## 2. 场景步骤

| Step | 动作 | From → To | 可观察结果 | 断言 |
| ---- | ---- | --------- | ---------- | ---- |
| S1.1 | 任一语言打开页面 | copy-idle → copy-idle | `#hero-title` 非空 | `landing.hero.statesWhatItIs` |
| S1.2 | 看首屏截图 | copy-idle → copy-idle | `#hero-shot` 的 src 属于本语言目录 | `landing.hero.screenshotMatchesTheLanguage` |
| S2.1 | 看平台行 | viewport-desktop → viewport-desktop | 三行 href 都是 `releases/latest` | `landing.install.eachPlatformLinksToTheRelease` |
| S2.2 | 点复制 | copy-idle → copy-copied | `#copy-status` = 已复制，剪贴板有命令 | `landing.install.copyReportsSuccess` |
| S3.1 | 读节奏段 | copy-idle → copy-idle | 25/5/15 都在，10 段，段宽随时长 | `landing.rhythm.statesTheDefaultSchedule` |
| S3.2 | 扫图库 | copy-idle → copy-idle | 4 张，全部解码 | `landing.gallery.showsFourRealScreens` |
| S4.1 | 点语言 | lang-en → lang-zh | `.nav-language` 指向另一页且返回 200 | `landing.chrome.languageSwitchKeepsTheSection` |
| S4.2 | 点主题 | theme-light → theme-dark | `aria-pressed` 翻转，刷新后仍是暗色 | `landing.chrome.themeTogglePersists` |

## 3. 功能点与画布

| F-ID | 功能 | 承载板 |
| ---- | ---- | ------ |
| F1.1 | 首屏说明它是什么 | Desktop-{EN,ZH}-{Light,Dark} |
| F1.2 | 首屏主按钮指向 releases | 同上 |
| F1.3 | 首屏截图属于本语言 | 同上 |
| F1.4 | 主题切换保留选择 | Desktop-EN-Dark · Desktop-ZH-Dark |
| F2.1 | 语言切换跳到对应页 | Desktop-ZH-Light（`nav-language`） |
| F3.1 | 默认节奏按比例画出 | 四块桌面板 |
| F4.1 | 图库四张真实截图 | 四块桌面板 |
| F4.2 | 带弹窗的那一段按主题换图 | 四块桌面板 |
| F5.1 | 安装段三条平台与一条命令 | 四块桌面板 |

没有 `noDesign`：九条都有界面。

## 4. 这一片实际改了什么

### 4.1 内容

- 六段收成五段：英雄 / 节奏 / 该休息时 / 界面 / 安装，停在页尾的「名字的来处」不算独立一节。
  删掉的是与英雄重复的 caption、与节奏段重复的 timeline-note、与平台行重复的安装说明。
- 中英各一套截图。中文页只用 `docs/images/zh-Hans/`，检查会逐张核对前缀。
- 中文按说明文重写，去掉直译骨架：`不只是`、`让你的`、`一种`、`同一种`、`仪表盘`、
  `恰到好处` 一类词由 `tools/landing/lint-copy.mjs` 挡下。
- 数字只出现一次：节奏段一行写全 `25 分钟工作 · 5 分钟休息 ×4 · 15 分钟长休息 = 160 分钟`；
  进度条的段宽就是分钟数，图与字对不上会同时红。

### 4.2 实现

- 两页由 `tools/landing/build.mjs` 从 `docs/landing/copy.json` 生成，markup 只有一份。
- 颜色全部来自 `docs/landing-tokens.css`（`03` 生成），页面与样式表里没有裸 hex
  —— 连 `<meta name="theme-color">` 那两条也删了，改由 `color-scheme` 承担。
- 中文换成 LXGW WenKai 子集（92 + 81 KB，比原来两份 Noto 各 133 KB 小），与 app 同一款字。
- 弹窗按主题成对出图；浅色面板出现在暗色页面上不算同一个应用。

### 4.3 截图

`make screenshots` 重出两种语言各 9 张。中文休息窗里那句以前是「望向窗外，直到眼睛放松。」——
牌组在 `24533ed` 已换成诗句，那张图是旧文案，等于给用户看了一个 app 不会画的画面。
夹具改成牌组第一条：`停琴伫凉月，灭烛听归鸿。`

## 5. 规则（已并入全局）

1. **成对的图必须各用各的**：语言、亮暗两轴都要成对交付、分别验收，不许拿另一套顶替。
2. **截图里的字必须是 app 真能画出来的**：夹具取牌组的第一条，不另编一句。
3. **同一段话只说一次**：一条主张属于一个段落，由 lint 机械核对，不靠记性。

## 6. 未做

- **画布是渲染结果的陈列，不是重画的稿**：四块屏幕板装的是 `verify.mjs` 出的整页 PNG。
  好处是与实现逐像素一致；代价是它不能当"改之前先看"的稿。若要做后者，应另开一片，
  按 `04` 的故事板重画，而不是把这块充数。
- **老画布已删除**（2026-12-06 你确认）：`artifacts/fermata-landing`（11-26）与
  `artifacts/fermata-landing-布局与内容重设计`（11-29）两份旧稿已从 OA 注销并移出仓库。
  同一天清掉的还有四份中途重设计稿（`fermata-appearance-sounds-对齐重设计`、
  `fermata-popover-settings-入口重设计`、`fermata-schedule-exceptions-分组与间距`、
  `fermata-skip-时间选择器现代化重设计`，各 2 板，无任何文档引用）。
  现行只有 `fermata-landing-2026-12-重设计` 与 app 本体的 `fermata-ui-ux-design`。
  要找回，git 历史里仍在删除之前的父节点。
- **改文案后要重出字体**：`docs/fonts/*.woff2` 的字集来自 `docs/landing/copy.json`，
  加一句新话若含新字，需要重跑
  `python3 tools/fonts/subset.py … --landing`。漏了不会静默：`verify.mjs` 会把标题
  渲染两次（原样 / 强制 `serif`）并比较像素，字体没生效就红。
