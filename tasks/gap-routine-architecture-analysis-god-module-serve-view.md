---
id: gap-routine-architecture-analysis-god-module-serve-view
title: "architecture-analysis: package fan-in is structural (shared render
  leaf), but two files remain >1300 lines mixing per-domain card renderers, page
  styles, markdown, and nav chrome —"
status: ready
labels:
  - gap
  - routine-filed
  - architecture-analysis
parent: null
children: []
extra: {}
---
## Finding
package fan-in is structural (shared render leaf), but two files remain >1300 lines mixing per-domain card renderers, page styles, markdown, and nav chrome — the documented follow-on increment from task god-package-serve-view-fanin-516 (done)

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796343923635` · ts `2026-12-04T00:25:23.635Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`renderDashboardPage`、`renderGoalCard`、`renderTaskCard`、`renderMarkdown`、`pageStyles`、`shellStyles`
- 涉及文件：
- `packages/quay/src/serve/view/serve-dashboard.ts:1`
- `packages/quay/src/serve/view/serve-render.ts:1`
- `packages/quay/src/serve/view/serve-live-cell.ts:1`
- kind：`god-package`
- verdict：`god-package: serve/view fanIn=516 (repo max) fanOut=193, 7 files / 84 entities; serve-dashboard.ts 1468 lines, serve-render.ts 1310 lines`

## Requested action
continue the increment: split serve-render.ts into styles / markdown / nav-chrome modules and move the remaining per-domain card renderers out of serve-dashboard.ts

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-04T00:25:23.635Z

## Disposition（处置结论，可核）

复核时间 2026-12-04，本任务 worktree `gap-routine-architecture-analysis-god-module-serve-view`（fork point = develop `d9f29ac`）。

### 1. 载体复核：finding 属实，但它量的是 quay 仓，不是本仓

`.quay/routine-findings.jsonl:182` 逐字存在该条 finding（kind=finding，findingId `god-module-serve-view`，runId `architecture-analysis-1796343923635`，ts `2026-12-04T00:25:23.635Z`），涉及的 3 个文件全部位于 `packages/quay/src/serve/view/`。本仓是 Go 仓，这些路径在**任何 ref** 上都不存在：

```
git log --all --oneline -- packages/quay/src/serve/view/serve-dashboard.ts | wc -l   # 0
git ls-tree -r --name-only develop | grep -c '^packages/quay/'                        # 0
test -e packages/quay && echo EXISTS || echo ABSENT                                   # ABSENT
archguard.config.json 的 diagrams[0].language                                         # "go"
```

产出本 finding 的 probe（`architecture-analysis`，`DEFAULT_PROBE_ROUTINE_DECLS` 无条件装配）正文是 “Analyze the quay codebase”，但 finding 按**运行它的 workspace**（本仓）立案 ⇒ finding 落到本仓 store，而代码在 quay 仓。

→ **处置边界**：按本仓 `CLAUDE.md` §Quay Workspace Boundary，修复属于另一仓库的 routine finding 只能 **report only** —— 不在本仓实现、不派 agent、不改 quay 仓。故本任务无代码变更，Touches 只含本任务文件。

### 2. 在 owner 仓只读复核：finding 读数仍成立，requested action 两个半边都未完成

对着 quay 仓 `develop`（`7c35f65d7`，只读 `git show` / `git grep`）：

| 量 | finding | quay develop 实测 |
|---|---|---|
| serve-dashboard.ts 行数 | 1468 | 1468（98,875 bytes，40 个 `^export`） |
| serve-render.ts 行数 | 1310 | 1310（72,182 bytes，41 个 `^export`） |
| serve-live-cell.ts 行数 | —（finding 列了该文件） | 430（25,158 bytes） |
| serve/view fanIn / fanOut | 516 / 193 | 515 / 193 |
| serve/view entityCount / cycleCount | 84 / — | 86 / 0 |
| `renderDashboardPage` | :1 | serve-dashboard.ts:897 |
| `renderGoalCard` | :1 | serve-dashboard.ts:638 |
| `renderTaskCard` | :1 | serve-dashboard.ts:459 |
| `renderMarkdown` | :1 | serve-render.ts:605 |
| `pageStyles` | :1 | serve-render.ts:78 |
| `shellStyles` | :1 | serve-render.ts:567 |

指标来源：owner 仓 `.archguard/metrics-history.jsonl` 最新一行 `ts=2026-12-04T00:26:33.759Z`（scopeKey `26b300e9`，sources `/data/home/yale/work/quay/packages/quay/src`）。即：两个文件仍 >1300 行，requested action 的「serve-render.ts → styles / markdown / nav-chrome」与「serve-dashboard.ts 剩余 per-domain card renderer 迁出」在 owner 仓都**未完成**。

### 3. 「已有机制在管、失败在哪一步」

owner 仓已就同一 subject 完成三条 peer 任务（均 done，可核）：

| 机制（quay 任务） | 管什么 | 失败在哪一步 |
|---|---|---|
| `gap-routine-architecture-analysis-god-package-serve-view`（done） | 复核包级 fanIn=564，裁定「三个 >1300 行文件要一起拆」，把 serve-i18n 记为下一增量 | 只分析，未执行 |
| `gap-routine-architecture-analysis-god-package-serve-view-7368b251`（done） | 执行 serve-i18n.ts 2780→124 行 barrel + 15 个 i18n 数据模块 | 只做了 i18n 半边 |
| `gap-routine-architecture-analysis-god-package-serve-view-fanin-516`（done） | 执行 serve-dashboard.ts 第一刀：抽出 serve-live-cell.ts（1863→1480 行） | 其 §2/§6 明确把「serve-dashboard 剩余 per-domain card renderer」「serve-render.ts page chrome」记为后续独立增量 |

**失败在哪一步（一句话）**：拆分方案与第一刀都已在 owner 仓做完并记录，但剩余两个增量**没有在 owner 仓立案执行** —— 复核 owner 仓 `tasks/`：非 done/superseded 任务中 grep `serve-render` / `card renderer` / `serve-dashboard` 命中 0；全库 grep `split serve-render` 命中 0。而本次 finding 被 architecture-analysis probe 从本仓（consumer workspace）跑出来、按本仓立案，本仓无对应代码（Go 仓，`packages/quay/` 不存在），按 workspace boundary 也不能代为执行 ⇒ 同一 subject 以 module 级复发。

**下一步执行增量（应在 quay 仓立案并执行，不在本任务）**：`packages/quay/src/serve/view/serve-render.ts`（1310 行）→ styles / markdown / nav-chrome 模块；`serve-dashboard.ts`（1468 行）剩余的 per-domain card renderer 迁出。可核判据示例：两文件行数各降 ≥300、导出面经 barrel 原样 re-export（importer 零改动）、`node --test packages/quay/test/directory-cycle.test.mjs` 零目录环、`tsc --noEmit -p packages/quay/tsconfig.json` 全绿。⛔ 本仓侧不做。

### 4. 结论（⛔ 不是「已注意到」）

1. finding 属实，且在 owner 仓未消失（§2 读数）。
2. 本仓对该 finding 的正确处置是 **report only**（workspace boundary；路径与语言都不在本仓，本仓无对应代码可改）。
3. owner 仓已有机制在管且失败点已定位（§3：方案 + 第一刀 done，剩余增量无执行任务）；本任务不越界执行，也不在 quay 侧立任务。
4. 本 finding 在本仓复发的根因是**跨仓路由**：probe 被要求分析 quay 代码，finding 却按运行它的 workspace 立案。建议 routine 侧按 finding 所属 repo 路由或丢弃；该改动不在本任务 Touches 内，故只记录。

### 5. 复核命令（可重跑）

```bash
# 本仓：路径不存在于任何 ref
git -C /data/home/yale/work/meta-cc log --all --oneline -- packages/quay/src/serve/view/serve-dashboard.ts | wc -l   # 0
git -C /data/home/yale/work/meta-cc ls-tree -r --name-only develop | grep -c '^packages/quay/'                        # 0
test -e /data/home/yale/work/meta-cc/packages/quay && echo EXISTS || echo ABSENT                                      # ABSENT

# owner 仓：行数 / 符号 / 指标
cd /data/home/yale/work/quay
git show develop:packages/quay/src/serve/view/serve-dashboard.ts | wc -l   # 1468
git show develop:packages/quay/src/serve/view/serve-render.ts | wc -l      # 1310
git show develop:packages/quay/src/serve/view/serve-live-cell.ts | wc -l   # 430
git grep -n 'export function renderDashboardPage\|export function renderGoalCard\|export function renderTaskCard\|export function renderMarkdown\|export function pageStyles\|export function shellStyles' develop -- packages/quay/src/serve/view
grep '"serve/view"' .archguard/metrics-history.jsonl | tail -1

# owner 仓：同 subject 机制与执行缺口
grep -m1 '^status:' tasks/gap-routine-architecture-analysis-god-package-serve-view-fanin-516.md   # done
```

### 6. 读数（ADR-007）
- L_G archguard: package=quay/src/serve/view fanIn=515 fanOut=193 cycleCount=0 entityCount=86 dashboard_lines=1468 render_lines=1310 ts=2026-12-04T00:26:33.759Z
- L_D: not-applicable —— 本任务为 report-only，delta 只有任务记录文件，无代码行可比（不伪造 code:doc 读数）

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-module-serve-view`（routine `architecture-analysis`，runId `architecture-analysis-1796343923635`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `tasks/gap-routine-architecture-analysis-god-module-serve-view.md`