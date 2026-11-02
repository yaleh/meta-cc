---
id: gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub
title: "architecture-analysis: archguard flags packages/quay/src at fanIn 398 /
  fanOut 424 across 30 files / 298 entities (highest non-leaf hub in scope
  075f2c0c); observation.ts is 3,907 "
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
archguard flags packages/quay/src at fanIn 398 / fanOut 424 across 30 files / 298 entities (highest non-leaf hub in scope 075f2c0c); observation.ts is 3,907 lines / 169 exports, init.ts 2,965 / 50, mcp-handlers.ts 1,202 / 11, config-validate.ts 1,028 / 6.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793640438755` · ts `2026-11-02T17:27:18.755Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`classifyConfig`、`upgradeConfigContent`、`liveSessionIdForPid`、`readTaskStatusAtRef`、`registerAllHandlers`
- 涉及文件：
- `packages/quay/src/observation.ts:221`
- `packages/quay/src/init.ts:177`
- `packages/quay/src/init.ts:526`
- `packages/quay/src/mcp-handlers.ts:1084`
- `packages/quay/src/config-validate.ts:1`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Continue DIR-133 extension-point slicing (observation.ts's remaining seams, mcp-handlers by handler domain) and add a fanIn/fanOut ratchet aligned with the existing directory-cycle and architecture-boundaries guards; removing the re-export barrel requires a separate 64-consumer migration decision. Testable AC: no root module exceeds 1,500 lines and a fixture-armed fanIn threshold gate fails on a synthetic over-coupled package.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-02T17:27:18.755Z

## Disposition

复核时间 2026-11-03，worktree `gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub`（fork point = develop `8cc50ba`）。

### 1. 载体复核：finding 属实，但它量的是 quay 仓，不是本仓

`.quay/routine-findings.jsonl` 中该条 finding 逐字存在（kind=finding，runId `architecture-analysis-1793640438755`，ts `2026-11-02T17:27:18.755Z`），涉及的 5 个文件全部位于 `packages/quay/src/`。本仓是 Go 仓，这些路径在**任何 ref** 上都不存在：

```
history_commits=0 path=packages/quay/src/observation.ts      worktree=ABSENT
history_commits=0 path=packages/quay/src/init.ts             worktree=ABSENT
history_commits=0 path=packages/quay/src/mcp-handlers.ts     worktree=ABSENT
history_commits=0 path=packages/quay/src/config-validate.ts  worktree=ABSENT
```

本仓自己的 archguard scope 是 Go：`archguard.config.json` → `name=architecture sources=["."] language=go`，不可能产出 `packages/quay/src` 的 TS 包读数。产出本 finding 的 probe（`probes/architecture-analysis.md`）正文第一句即 “Analyze the quay codebase”。

→ **处置边界**：按本仓 CLAUDE.md 的 Quay Workspace Boundary，修复属于 quay 仓的 routine finding 只能 **report only** —— 不建本地实现任务、不派 agent、不改 quay 仓。故本任务无代码变更，Touches 只含本任务文件。

### 2. 在 owner 仓只读复核：finding 的读数仍成立

对着 quay 仓 `develop` 只读复核（`git show develop:<path> | wc -l`）：

| 量 | finding | quay develop 实测 |
|---|---|---|
| observation.ts 行数 | 3,907 | 3907 |
| init.ts 行数 | 2,965 | 2965 |
| mcp-handlers.ts 行数 | 1,202 | 1202 |
| config-validate.ts 行数 | 1,028 | 1028 |
| 根模块 >1,500 行（Requested action 的终态要求为 0） | 待办 | `init.ts`、`observation.ts` 两个仍 >1500 |

即 finding 描述的问题在 owner 仓**未消失**，Requested action 的 “no root module exceeds 1,500 lines” 终态尚未达成。

### 3. 「已有机制在管、失败在哪一步」——由 owner 仓的同一 subject 任务给出可核结论

quay 仓已就同一 subject 立过并完成两条 peer 任务（均 done，可核）：

- `gap-routine-architecture-analysis-fan-hub-quay-src` — status=done，head commit `0b7cd6f2e`
- `gap-routine-architecture-analysis-god-package-quay-src-root` — status=done，head commit `8fa4e8699`

其处置结论（摘要）：observation.ts 已按责任切成 4 个 seam（4797→3907 行，re-export barrel 是给 64 个 consumer 的刻意 facade）；init.ts 已按 DIR-133 扩展点判据切出 provider registry 等面（4214→2965 行）。已有机制与失败点：

| 机制 | 管什么 | 失败在哪一步 |
|---|---|---|
| `plugin/scripts/import-graph-check.ts` | value/type SCC、层间越界 | 无 god-package / fanIn 维度 |
| `packages/quay/test/directory-cycle.test.mjs` | 目录级环 | 只判环，不判 fanIn/fanOut 集中度 |
| `packages/quay/test/architecture-boundaries.test.mjs` | 责任边界 | 不判包级 hub |
| archguard `get_package_metrics` | 记录 fanIn/fanOut | **只记录、无阈值判定** ⇒ 能检出 god-package，不能挡住 |

本任务对 owner 仓实跑（只读）：上述两个 guard 测试文件均存在；`fanInThreshold` 类阈值的代码命中数为 0。即 finding 的 Requested action（补 fanIn/fanOut 棘轮）正好落在 owner 仓「只记录、不判定」的缺口上，属于 owner 仓的下一个增量，不在本仓实现。

### 4. 结论（⛔ 不是「已注意到」）

1. finding 属实，且在 owner 仓未消失（§2 读数）。
2. 本仓对该 finding 的正确处置是 **report only**（Workspace boundary；路径与语言都不在本仓，本仓无对应代码可改）。
3. 修复路径已由 owner 仓的 done peer 任务裁定并推进到「缺 fanIn/fanOut 阈值棘轮」这一步（§3）；本任务不重复执行，也不越界改 quay 仓。
4. 本 finding 在本仓复发的根因是**跨仓路由**：`architecture-analysis` probe 被要求分析 quay 代码，finding 却按**运行它的 workspace**（本仓）立案。本仓可核证据：probe 正文 “Analyze the quay codebase”，且本仓 archguard scope 为 `language=go`。这是本仓侧的机制缺口（报告对象是 quay，落点却在本仓），建议在 routine 侧按 finding 所属 repo 路由或丢弃；该改动不在本任务 Touches 内，故只记录。

### 5. 复核命令（可重跑）

```bash
# 本仓：路径不存在于任何 ref
git -C /data/home/yale/work/meta-cc log --all --oneline -- packages/quay/src/observation.ts | wc -l   # 0
test -e /data/home/yale/work/meta-cc/packages/quay && echo EXISTS || echo ABSENT                    # ABSENT
node -e 'const c=require("/data/home/yale/work/meta-cc/archguard.config.json");console.log(c.diagrams[0].language)'  # go

# owner 仓：行数读数 + peer 任务 + 守卫
git -C /data/home/yale/work/quay show develop:packages/quay/src/observation.ts | wc -l    # 3907
git -C /data/home/yale/work/quay show develop:packages/quay/src/init.ts | wc -l           # 2965
grep -m1 '^status:' /data/home/yale/work/quay/tasks/gap-routine-architecture-analysis-fan-hub-quay-src.md  # done
ls /data/home/yale/work/quay/packages/quay/test/directory-cycle.test.mjs /data/home/yale/work/quay/packages/quay/test/architecture-boundaries.test.mjs
```

### 6. 读数（ADR-007）
- L_G archguard: package=quay/src fanIn=398 fanOut=424 cycleCount=0 entityCount=298 ts=2026-11-02T17:28:56.752Z（owner 仓 `.archguard/metrics-history.jsonl:407`，与本 finding 的 398/424/298 逐字相符）
- L_D: not-applicable —— 本任务为 report-only，delta 只有任务记录文件，无代码行可比（不伪造 code:doc 读数）

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-quay-src-root-fan-hub`（routine `architecture-analysis`，runId `architecture-analysis-1793640438755`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `tasks/gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub.md`
