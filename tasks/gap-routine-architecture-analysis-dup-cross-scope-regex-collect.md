---
id: gap-routine-architecture-analysis-dup-cross-scope-regex-collect
title: "architecture-analysis: both helpers allocate an array, exec a global
  regex in a while-loop pushing group 1, then newline-join; the previous round's
  19-group exemption classified th"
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
both helpers allocate an array, exec a global regex in a while-loop pushing group 1, then newline-join; the previous round's 19-group exemption classified this non-archive, non-fixture pair as a frozen fixture and missed it

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796343923635` · ts `2026-12-04T00:25:23.635Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`regexBodies`、`fencedBodies`
- 涉及文件：
- `packages/quay/src/core/criterion-fidelity.ts:110`
- `plugin/scripts/shipped-shell-reachability.ts:230`
- kind：`duplication`
- verdict：`duplication: live↔live Type-2 structural clone (hash c85844e3, 73 normalized tokens / 6 statements / 7 savable lines) across the core and plugin/scripts scopes`

## Requested action
extract a shared `collectMatches(re, text)` helper in core and delegate both call sites (plugin/scripts already imports packages/quay/src, so the dependency direction stays acyclic)

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-04T00:25:23.635Z

## 验证记录（只读跨仓处置，2026-12-04）

### 1. 载体记录复核：finding 逐字存在

本仓 `.quay/routine-findings.jsonl:181`（kind=finding）逐字命中：`findingId=dup-cross-scope-regex-collect`，`runId=architecture-analysis-1796343923635`，`ts=2026-12-04T00:25:23.635Z`，`symbols=["regexBodies","fencedBodies"]`，`files` 两条与正文一致。同轮 filing-round（`:192`）的 `dedup_state` 记：`matchedKey="symbols:fencedbodies,regexbodies"`、`accepted:true`、`state:"novel"`、`reason="accepted: actionable, novel, within rate"`。

### 2. 读数复核：finding 量的是 quay 仓，本仓没有这条面

本仓 `/data/home/yale/work/meta-cc`：

- `git ls-files packages/quay/src/core/criterion-fidelity.ts plugin/scripts/shipped-shell-reachability.ts | wc -l` = **0**
- `git log --all --oneline -- <same two paths> | wc -l` = **0**
- `ls -d packages plugin` = **No such file or directory**

owner 仓 `/data/home/yale/work/quay`（`develop` = `7c35f65d7`）：

- `packages/quay/src/core/criterion-fidelity.ts:110` = `export function regexBodies(mechanism: string): string`，110–116 行：数组 → 全局正则 → `while ((m = re.exec(...))) bodies.push(m[1])` → `bodies.join("\n")`。
- `plugin/scripts/shipped-shell-reachability.ts:230` = `function fencedBodies(markdown: string): string`，230–236 行：同一形状（数组 / 全局正则 / while-exec 推 `m[1]` / `join("\n")`），只是正则不同（`` /^```[^\n]*\n([\s\S]*?)^```/gm ``）。
- `git grep collectMatches` on `develop`/`author`/`HEAD` over `packages/quay/src` + `plugin/scripts` = **0** ⇒ 请求的抽取尚未发生。

即：finding 的结构观察（Type-2 形状）属实，但路径与行号全部属于 quay 仓。

### 3. 已有机制在管、失败在哪一步

**owner 仓已就同一对给出裁定。** quay `.quay/routine-findings.jsonl:3845`（runId `architecture-analysis-1793965687346`，ts `2026-11-06T11:48:07.346Z`）的 finding `dup-regex-bodies-vs-fenced-bodies` 与本次**同 symbols、同 files、同 archguard hash `c85844e3d9`**：

- verdict：`PLAUSIBLE but not actionable`
- rationale：`archguard detect_duplicates` 之所以把它们成组，是因为检测器**同时归一化 BOTH identifiers and literals** —— 一个抽取 `new RegExp(...)` 构造体（扫描面覆盖签名），一个抽取 ``` fenced markdown 块；共享 helper 会把两个无关扫描器耦合起来。
- suggestedAction：`leave — no extraction`。

同轮 filing-round（`:3847`）的 `action` 闸据此**拒绝立案**：`action: finding declares no requested action ... ⇒ a measurement, not work`（`filed` 列表里没有它）。

**失败在哪一步（可核）：**

1. **探针目标 ≠ 落账 store。** meta-cc 的 quality probe 轨默认装配 `architecture-analysis`，探针正文写死 “Analyze the quay codebase”，archguard scope 也是 quay 的；于是 finding 属于 quay 仓，却按“运行它的 workspace”写进 `/data/home/yale/work/meta-cc/tasks`。本仓在任何 ref 上都没有 `packages/` / `plugin/`（§2）。这是消费仓侧的机制缺口，前序报告 `gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace` §2 已定位同一错位。
2. **负面裁定没有持久去重键。** owner 的 `leave — no extraction` 只写在 finding 记录里，不产生任务；而 `routine-file-gate.ts` 的 dedup 键是**本地 task store** 的精确符号集（`symbols:<sorted…>`）。所以同一对在 owner 已判“不做”，在消费仓仍读到 `state:"novel"`，被当作新工作立案。
3. **本轮豁免口径。** 同轮 scan-round（`:180`）notes 记：`19 root-scope groups = 10 archive-involving + 8 criterion-fidelity fixture (both exempt) + 1 live↔live pair (reported)` —— 本对是唯一被上报的 live↔live 组。finding rationale 中“上一轮把它当 frozen fixture 而漏掉”的措辞不精确：文件记录显示是**本轮不再按 fixture 豁免并上报**，不是上一轮漏报；结论不受影响。

### 4. 处置结论（AC2 的可核分支）

按本仓 `CLAUDE.md` 的 **Quay Workspace Boundary**：修复属于另一仓库的 routine finding 只能 **report only** —— ⛔ 不建本地实现任务、不派 agent、不改 `/data/home/yale/work/quay`。叠加 owner 仓已就同一对裁定 **不抽取**（共享 helper 会耦合两个无关扫描器），故：

- **不修**：请求动作（抽 `collectMatches`）的修复面在 quay 仓，且与 owner 的 `leave — no extraction` 裁定相反；本仓没有该代码面。
- **本任务的实际处置 = 记录并上报**：把“载体属实 / 读数逐字命中 owner 仓 / owner 已裁定不抽取 / 失败在探针 target 与落账 store 不同仓 + 负面裁定无跨 store 持久去重键”写进任务正文，供例程维护者把“probe target 绑定宿主仓，或按 finding 所属 repo 路由”作为后续增量。
- 遗留（归属 quay 仓，不在本仓执行）：① 探针正文的 quay 硬编码；② owner `leave` 裁定能否升级为跨 store 的持久 disposition 键；③ 本对是否真要提取（owner 结论：不提取）。

### 5. 复核命令（可重跑）

```bash
M=/data/home/yale/work/meta-cc; Q=/data/home/yale/work/quay
git -C "$M" ls-files packages/quay/src/core/criterion-fidelity.ts plugin/scripts/shipped-shell-reachability.ts | wc -l   # 0
git -C "$M" log --all --oneline -- packages/quay/src/core/criterion-fidelity.ts plugin/scripts/shipped-shell-reachability.ts | wc -l  # 0
git -C "$Q" rev-parse --short develop                                        # 7c35f65d7
git -C "$Q" show develop:packages/quay/src/core/criterion-fidelity.ts | sed -n '110,116p'
git -C "$Q" show develop:plugin/scripts/shipped-shell-reachability.ts | sed -n '230,236p'
git -C "$Q" grep -l collectMatches develop -- packages/quay/src plugin/scripts | wc -l   # 0
```

## ADR-007 暗轴记录
- 该轴仍暗,理由:只读跨仓处置，worktree 相对 develop 代码增量为 0 行（numstat 为空），本仓无该 finding 的代码面可评测

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-cross-scope-regex-collect`（routine `architecture-analysis`，runId `architecture-analysis-1796343923635`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `tasks/gap-routine-architecture-analysis-dup-cross-scope-regex-collect.md`
