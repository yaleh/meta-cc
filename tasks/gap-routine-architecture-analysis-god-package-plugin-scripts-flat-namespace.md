---
id: gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace
title: "architecture-analysis: archguard scope 4747cc54 flags plugin/scripts as
  one (root) package of 317 top-level .ts files / 4776 entities / 204,421 lines
  with no domain subdirectories;"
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
archguard scope 4747cc54 flags plugin/scripts as one (root) package of 317 top-level .ts files / 4776 entities / 204,421 lines with no domain subdirectories; the six largest modules alone total 24,282 lines (worker-driver 7156, full-suite-runner 5866, open-semantic-discovery-routine 5668, goal-driver 5238, driver-runtime 5178, quality-gate-driver 4603).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793640438755` · ts `2026-11-02T17:27:18.755Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`runResidentLoop`、`runAutoTightenPass`、`isFinalState`、`withPerFileCpuPreload`、`sha256Of`
- 涉及文件：
- `plugin/scripts/worker-driver.ts:5829`
- `plugin/scripts/full-suite-runner.ts:239`
- `plugin/scripts/open-semantic-discovery-routine.ts:227`
- `plugin/scripts/goal-driver.ts:104`
- `plugin/scripts/driver-runtime.ts:1`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
First add a zero-file-move domain-declaration conformance check, then make build/resolve/check-set/symlink subdirectory-aware and migrate one domain (drivers/ checkers/ routines/ lib/) per task — the flat namespace is load-bearing today (build-plugin-dist glob, resolveKernelSibling, select-static-checks-for-touches glob, 61 symlinks).

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-02T17:27:18.755Z

## Disposition

复核时间 2026-11-03；worktree `task/gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace` @ develop `efb4768`（与 main 同点）。Touches 仅本任务文件 ⇒ 本任务为**只读处置**，不改任何代码。

### 1. 读数复核：finding 的主量逐字命中 **quay** 仓（不是本仓）

复核 root = `/data/home/yale/work/quay`（HEAD `8ab2c4d49`）。

| 量 | finding | 本次实测 | 复核命令 |
|---|---|---|---|
| top-level `.ts` 数 | 317 | **317** | `git ls-files 'plugin/scripts/*.ts' \| wc -l` |
| 总行数 | 204,421 | **204,421** | `git ls-files -z 'plugin/scripts/*.ts' \| xargs -0 wc -l \| tail -1` |
| worker-driver.ts | 7,156 | **7,156** | `wc -l plugin/scripts/worker-driver.ts` |
| full-suite-runner.ts | 5,866 | **5,866** | 同上 |
| open-semantic-discovery-routine.ts | 5,668 | **5,668** | 同上 |
| goal-driver.ts | 5,238 | **5,238** | 同上 |
| driver-runtime.ts | 5,178 | **5,178** | 同上 |
| quality-gate-driver.ts | 4,603 | **4,603** | 同上 |
| `runResidentLoop` | :5829 | **:5829** | `grep -n 'export async function runResidentLoop' plugin/scripts/worker-driver.ts` |
| `withPerFileCpuPreload` | :239 | **:239** | `grep -n 'export function withPerFileCpuPreload' plugin/scripts/full-suite-runner.ts` |
| `open-semantic-discovery-routine.ts:227` | `sha256Of` | **:227** `export const sha256Of = (s) => createHash("sha256")…` | `sed -n '227p' plugin/scripts/open-semantic-discovery-routine.ts` |
| archguard 实体 / 耦合 | 4,776 entities | **4,776 entities / 301 files / fanOut=7358 / fanIn=3938 / cycles=0**（@ `2026-11-02T17:29:48Z`，立案后 2 分钟） | `.archguard/metrics-history.jsonl` scope `4747cc54` 末行求和 |
| scope `4747cc54` 归属 | — | quay `.archguard/query/manifest.json` → label `scripts (typescript)` | `python3 -I -c '…json…'` |
| 61 个符号链接 | 61 | **61** | `git ls-files -s experiments/quay-perpetual-stream/scripts \| awk '$1=="120000"' \| wc -l` |

一处派生量不可复现：finding 称「the six largest modules alone total 24,282 lines」，而同一组六个文件的 `wc -l` 合计为 **33,709**（差 9,427）。每个主量都精确命中 ⇒ finding 成立，但探针的这个**汇总字段有算术错误**，引用时不要用 24,282。

反证（本仓没有这条面）：
- `git -C /data/home/yale/work/meta-cc ls-files plugin/scripts | wc -l` = **0**；`git log --all -- plugin/scripts | wc -l` = **0**；`ls plugin` = No such file。
- 本工作区 archguard 只注册 `4adffd43 meta-cc (go)`；`scope=4747cc54` 查询返回 `Scope "4747cc54" not found`。
- 本仓 CLAUDE.md「Quay Workspace Boundary」：修复属于另一仓库的 finding **只能报告**，⛔ 不得建本地任务、不得派 agent、不得改该仓库。

### 2. 已有机制在管、失败在哪一步（AC2 的答案）

| 机制 | 管什么 | 失败在哪一步 |
|---|---|---|
| quay 仓自己的 `architecture-analysis` 例程 + 任务 store | 这个 god-package 的立案与处置 | **没失败：它一直在管。** 同一扁平包已三次立案并全部 done：`gap-routine-architecture-analysis-plugin-scripts-flat-god-directory`（2026-10-22）、`gap-routine-architecture-analysis-god-package-plugin-scripts`（2026-10-31）、`gap-routine-architecture-analysis-god-package-plugin-scripts-cef0939f`（2026-11-02） |
| quay `routine-file-gate.ts` 的 quality / dedup / rate 三道闸 | 防重复立案 | dedup subject 键 = **精确符号集**；god-package 的符号逐轮漂移 ⇒ 同一根包跨轮不被 dedup、只由 rate 兜底（cef0939f §2 已定位） |
| 增量①「god-package 按包身份做 dedup 键」 | 让复发收敛 | 已由 cef0939f 机械立案为 `gap-routine-file-gate-god-package-dedup-by-package-identity`，**2026-11-02 已 done** ⇒ 这一失败步已修 |
| meta-cc 的 quality driver probe 轨 | 默认装配 `architecture-analysis` | **失败在本仓这一侧**：`DEFAULT_PROBE_ROUTINE_DECLS`（插件 dist `scripts/dist/goal-driver.js:77831`）无条件装配该例程（interval:1440m），本仓 `.quay/config.yml` 的 `loop.routines` 并未声明它；而探针正文写死「Analyze the **quay** codebase」（`probes/architecture-analysis.md:12`），archguard scope 也是 quay 的 `4747cc54` / `075f2c0c`。于是消费者仓（meta-cc）的 anchor 量的是 quay 仓，却用 meta-cc 的 native provider 把 finding 写进 `/data/home/yale/work/meta-cc/tasks` |

**失败在哪一步（一句话）**：探针的**测量目标写死为 quay 仓**，而 finding 的**落账目标是宿主仓的 task store**——两者不是同一个仓。meta-cc 没有 `plugin/scripts` 这条面（git 历史 0 条），workspace boundary 又禁止写 quay，所以出现「立案成功、修复不可执行」，本任务就是这条错位被机械派发出来的产物。

### 3. 处置结论

- **不修布局**：修复面在 `/data/home/yale/work/quay`；请求动作自述扁平命名空间承重（`build-plugin-dist` 入口发现、`resolveKernelSibling`、`select-static-checks-for-touches` top-level glob、`experiments/quay-perpetual-stream/scripts/` **61 个符号链接**——本仓实测恰为 61）。这是「先让四条链支持子目录、再逐 domain 迁移」的多任务程序，且归属另一仓库。
- **不改本仓的 probe / 驱动代码**：探测目标与默认装配都在 quay 插件缓存里（`probes/architecture-analysis.md`、`scripts/dist/goal-driver.js`），不在本仓 git 树；本任务 Touches 只有本任务文件。
- **本任务的实际处置 = 报告**（AC2 允许的唯一分支）：把「主量逐字命中 / 汇总字段 24,282 不可复现 / 本仓无此路径 / 归属仓已有三次处置与 dedup 修复任务 / 失败发生在探针 target 与落账 store 不同仓」写进任务正文，供 quay 例程维护者把「探针 target 绑定宿主仓」作为后续增量。⛔ 不是「已注意到」结案。
- 遗留（归属仓后续增量，不在本仓执行）：① 探针正文的 quay 硬编码；② 「六个最大模块合计」的汇总口径（应为 33,709）。

### 4. 复核命令（可重跑）

```bash
Q=/data/home/yale/work/quay
git -C "$Q" ls-files 'plugin/scripts/*.ts' | wc -l                                   # 317
git -C "$Q" ls-files -z 'plugin/scripts/*.ts' | xargs -0 wc -l | tail -1              # 204421
wc -l "$Q"/plugin/scripts/{worker-driver,full-suite-runner,open-semantic-discovery-routine,goal-driver,driver-runtime,quality-gate-driver}.ts
git -C "$Q" ls-files -s experiments/quay-perpetual-stream/scripts | awk '$1=="120000"' | wc -l   # 61
git -C /data/home/yale/work/meta-cc ls-files plugin/scripts | wc -l                   # 0
```

### 5. 读数（ADR-007）
- L_G archguard: plugin_scripts_top_level_ts=317 lines=204421 entities=4776 fanOut=7358 fanIn=3938 cycles=0
- 该轴仍暗,理由:本任务为只读跨仓处置，worktree 相对 develop 无可评测代码增量（numstat 0 行），L_D 无读数对象

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-plugin-scripts-flat-namespace`（routine `architecture-analysis`，runId `architecture-analysis-1793640438755`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `tasks/gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace.md`