---
id: gap-routine-architecture-analysis-god-module-serve-io
title: "architecture-analysis: a four-file IO package carrying 66 entities —
  git-graph layout, task-graph layout, session routes, and delivery receipts all
  in one directory"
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
a four-file IO package carrying 66 entities — git-graph layout, task-graph layout, session routes, and delivery receipts all in one directory

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796343923635` · ts `2026-12-04T00:25:23.635Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`layoutGitGraph`、`layoutTaskGraph`、`gitGraphClientScript`、`handleSessions`、`sendSessionFrames`
- 涉及文件：
- `packages/quay/src/serve/io/serve-git.ts:1`
- `packages/quay/src/serve/io/serve-sessions.ts:1`
- `packages/quay/src/serve/io/serve-send.ts:1`
- kind：`god-package`
- verdict：`god-package: serve/io fanOut=245, 4 files / 66 entities; serve-git.ts 1203, serve-sessions.ts 772, serve-send.ts 644 lines`

## Requested action
split serve-git.ts into git-graph-layout / task-graph / client-script modules and move the session and send handlers into their own files

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-04T00:25:23.635Z

## Disposition

复核时间 2026-12-04；worktree `task/gap-routine-architecture-analysis-god-module-serve-io` @ develop `d9f29ac`（与 main 同点）。Touches 仅本任务文件 ⇒ 本任务为**只读处置**，不改任何代码。

### 1. 读数复核：finding 的主量逐字命中 **quay** 仓（不是本仓）

复核 root = `/data/home/yale/work/quay`（HEAD `7c35f65d7`，工作树只有 `.quay/` untracked 产物，源码区干净）。

| 量 | finding | 本次实测 | 复核命令 |
|---|---|---|---|
| `serve-git.ts` | 1203 lines | **1203** | `wc -l packages/quay/src/serve/io/serve-git.ts` |
| `serve-sessions.ts` | 772 lines | **772** | 同上 |
| `serve-send.ts` | 644 lines | **644** | 同上 |
| 第 4 个文件 | 「4 files」 | `serve-http-json.ts` **20** lines（四个文件合计 2639） | `wc -l packages/quay/src/serve/io/*.ts` |
| `serve/io` entities | 66 | **66** | quay `.archguard/metrics-history.jsonl`，`timestamp 2026-12-04T00:26:33.759Z` |
| `serve/io` fanOut | 245 | **245**（fanIn=24, cycleCount=0） | 同上 |
| `layoutGitGraph` | serve-git.ts | **:192** `export function layoutGitGraph(...)` | `grep -n 'export function layoutGitGraph' …/serve-git.ts` |
| `layoutTaskGraph` | serve-git.ts | **:353** `export function layoutTaskGraph(...)` | 同上 |
| `gitGraphClientScript` | serve-git.ts | **:469** `export function gitGraphClientScript(...)` | 同上 |
| `handleSessions` | serve-sessions.ts | **:132** `export async function handleSessions(` | `grep -n 'export async function handleSessions' …/serve-sessions.ts` |
| `sendSessionFrames` | serve-send.ts | **:132** `export function sendSessionFrames(` | `grep -n 'export function sendSessionFrames' …/serve-send.ts` |
| archguard scope `26b300e9` | — | label `src (typescript)`，source `/data/home/yale/work/quay/packages/quay/src`，generatedAt `2026-12-04T00:26:33.225Z` | quay `.archguard/query/manifest.json` |

全部主量逐字命中 ⇒ finding 成立，**它量的是 quay 仓**。

反证（本仓没有这条面）：
- `git -C /data/home/yale/work/meta-cc ls-files packages | wc -l` = **0**；`ls-files 'serve/*'` = **0**；三条 finding 路径各自 tracked = **0**（git 历史亦无 `packages/quay/`）。
- 本仓 `.archguard/query/manifest.json` 只注册 `4adffd43 meta-cc (go)`（source `/data/home/yale/work/meta-cc`）；`scope 26b300e9` 在本仓 archguard 里不存在。
- 本仓 `CLAUDE.md`「Quay Workspace Boundary」：修复属于另一仓库的 finding **只能报告**，⛔ 不得建本地任务、不得派 agent、不得改该仓库。

### 2. 已有机制在管、失败在哪一步（AC2 的答案）

| 机制 | 管什么 | 失败在哪一步 |
|---|---|---|
| quay 仓自己的 architecture-analysis 程序 + 任务板 | 这个 god-package 的立案与处置 | **没失败：它一直在管，且已做完上一轮。** `gap-routine-architecture-analysis-god-package-serve-fanout-556`（quay 仓，**done 2026-10-26**）把 `serve/` 拆成 `view / pages / io / store / feat / docs`，`serve/io/` 正是那次拆分造出的子包。本轮 `serve/io` 自身越过阈值是那次拆分的自然下一增量，归属 quay 仓任务板。 |
| quay 仓自己的 architecture-analysis 例程（`.quay/routine-findings.jsonl`） | god-package 立案 | **当前尚未接管这一轮**：quay store 里 `findingId=god-module-serve-io` 命中 **0**（它的最近一轮 architecture-analysis 于 2026-11-09 产出 0 findings）。本 finding 只存在于 **meta-cc** 的 `.quay/routine-findings.jsonl`。 |
| meta-cc 的 quality driver probe 轨 | 默认装配 `architecture-analysis` | **失败在本仓这一侧**：本仓 `.quay/config.yml` 的 `loop.routines` 只声明 `history-mining` / `self-validation`，并未声明 `architecture-analysis`；但 `DEFAULT_PROBE_ROUTINE_DECLS`（插件 dist `scripts/dist/goal-driver.js:78206`）无条件装配它（interval 1440m）。探针正文写死「Analyze the **quay** codebase」（`probes/architecture-analysis.md:12`），archguard scope 也是 quay 的 `26b300e9`。于是消费者仓 meta-cc 的 anchor 测的是 quay 仓，却用 meta-cc 的 native provider 把 finding 写进 `/data/home/yale/work/meta-cc/tasks`。 |

**失败在哪一步（一句话）**：探针的**测量目标写死为 quay 仓**，而 finding 的**落账目标是宿主仓（meta-cc）的 task store**——两者不是同一个仓。meta-cc 没有 `packages/quay/src` 这条面（git 历史 0 条），workspace boundary 又禁止写 quay ⇒ 出现「立案成功、修复不可执行」，本任务就是这条错位被机械派发出来的产物。

### 3. 处置结论

- **不修布局**：修复面在 `/data/home/yale/work/quay/packages/quay/src/serve/io/`；requested action（把 `serve-git.ts` 拆成 git-graph-layout / task-graph / client-script，并把 sessions / send handler 移出）是一个**真实的后续增量**，但归属另一仓库。
- **不改本仓的 probe / 驱动代码**：探测目标（`probes/architecture-analysis.md`）与默认装配（`scripts/dist/goal-driver.js`）都在 quay 插件缓存里，不在本仓 git 树；本任务 Touches 只有本任务文件。
- **本任务的实际处置 = 报告**（AC2 允许的唯一分支）：把「主量逐字命中 quay / 本仓无此路径 / 归属仓已有父级拆分（serve-fanout-556，done）且本轮是自然下一增量 / 失败发生在探针 target 与落账 store 不同仓」写进任务正文，供 quay 例程维护者与 quay 任务板接手。⛔ 不是「已注意到」结案。
- 遗留（归属仓后续增量，不在本仓执行）：① 探针 target 应绑定宿主仓（或按 repository 路由 finding）；② quay 任务板把 `serve/io` 的下一轮拆分立案并执行。

### 4. 复核命令（可重跑）

```bash
Q=/data/home/yale/work/quay
wc -l "$Q"/packages/quay/src/serve/io/*.ts                                        # 1203/20/644/772, total 2639
grep -n 'export function layoutGitGraph\|export function layoutTaskGraph\|export function gitGraphClientScript' "$Q/packages/quay/src/serve/io/serve-git.ts"   # 192/353/469
grep -n 'export async function handleSessions' "$Q/packages/quay/src/serve/io/serve-sessions.ts"   # 132
grep -n 'export function sendSessionFrames' "$Q/packages/quay/src/serve/io/serve-send.ts"          # 132
git -C /data/home/yale/work/meta-cc ls-files packages/quay/src/serve/io | wc -l    # 0
```

### 5. 读数（ADR-007）
- L_G archguard: serve_io_fanOut=245 fanIn=24 entityCount=66 cycles=0 files=4 lines=2639
- 该轴仍暗,理由:本任务为只读跨仓处置，worktree 相对 develop 无可评测代码增量（numstat 0 行），L_D 无读数对象

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-module-serve-io`（routine `architecture-analysis`，runId `architecture-analysis-1796343923635`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `tasks/gap-routine-architecture-analysis-god-module-serve-io.md`