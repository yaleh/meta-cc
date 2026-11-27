---
id: gap-routine-architecture-analysis-dup-turn-window-expansion
title: "architecture-analysis: The 11-line clamp-and-mark window loop
  (lo:=idx-N; clamp; hi:=idx+N; clamp; mark windowSet) is identical in both
  sibling functions after identifier normaliza"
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
The 11-line clamp-and-mark window loop (lo:=idx-N; clamp; hi:=idx+N; clamp; mark windowSet) is identical in both sibling functions after identifier normalization (Jaccard 1.00, 55 tokens), parameterized once as the const N and once as the argument n.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794504630752` · ts `2026-11-12T17:30:30.752Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ExpandContextTurns`、`ExpandContextTurnsCanonical`
- 涉及文件：
- `internal/mcp/filters/filters.go:305`
- `internal/mcp/filters/context_canonical.go:200`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract markWindow(windowSet map[int]bool, idx, radius, size int) and call it from both functions; add a unit test covering boundary indices 0, size-1 and out-of-range.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-12T17:30:30.752Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-turn-window-expansion`（routine `architecture-analysis`，runId `architecture-analysis-1794504630752`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Disposition

- 结论：**已有机制已修掉该重复；本次复核确认重复已消失，并把残留的 clamp 循环收敛为唯一具名实现 + 边界单测。**
- 复核发现：finding 记录于 `2026-11-12T17:30:30.752Z`，但它描述的两个 sibling 实现
  （`filters.ExpandContextTurns` + `filters.ExpandContextTurnsCanonical`）早在 **eb4a462**
  （commit date `2026-11-07 01:47:57 +0800`，*refactor(mcp): unify context-window expansion for claude
  and codex/all*，由 `gap-routine-architecture-analysis-dup-context-expansion-window` 处置）已合并为单一
  `expandContextWindow`；`git merge-base --is-ancestor eb4a462 develop` → 0，即修复已在基线。
- 失败在哪一步（可复现）：探针报告的 `internal/mcp/filters/filters.go:305` 与
  `internal/mcp/filters/context_canonical.go:200` 逐字对得上**修复前**的 `7ea17b5` 树 ——
  `git show 7ea17b5:internal/mcp/filters/filters.go | sed -n '305p'` → `idx, exists := uuidToIndex[uuid]`；
  `git show 7ea17b5:internal/mcp/filters/context_canonical.go | sed -n '200p'` → `lo := idx - n`。
  即 architecture-analysis 探针本次扫描的是**陈旧快照**（未刷新到 eb4a462 之后的树），报告的并非当前代码。
  同时 `plugin/scripts/routine-file-gate.ts` 的 dedup 闸只与 **OPEN** 的同键任务比对
  （同一轮 `.quay/routine-findings.jsonl` 的 rejected 理由原文即 "an equivalent finding is already OPEN
  on the board"）；旧 holder 已 done，于是同一重复被当作 novel 重新立案 —— 这是 finding 复发的机制缺口，
  位于 quay 插件仓库 `plugin/scripts/*`，按本仓库 Quay Workspace Boundary **只报告、不在本地修**。
- 残留处置（本任务实做）：当前树上已只有一个窗口实现
  （`grep -rn 'func ExpandContextTurns' --include=*.go .` → 1 处；`windowSet[i] = true` → 1 处），
  `filters.go` 已无任何窗口逻辑（`grep -c windowSet internal/mcp/filters/filters.go` = 0）。
  按 finding 的 Requested action，把残留的 clamped-window 循环抽成
  `markWindow(windowSet map[int]bool, idx, radius, size int)`，由 `expandContextWindow` 唯一调用；
  越界语义显式化（`idx < 0` 或 `idx >= size` 不标记任何下标）。

## Verification / Evidence

- `grep -rn "func ExpandContextTurns" --include=*.go .` → 仅 `internal/mcp/filters/context_canonical.go:132`
  （`ExpandContextTurnsCanonical`）；`ExpandContextTurns` 定义已不存在。
- `grep -rn "windowSet\[i\] = true" --include=*.go .` → 仅 `markWindow` 内唯一循环；
  `grep -rn "markWindow(" --include=*.go .` → 1 个定义 + 1 个调用点（`expandContextWindow`）。
- `grep -rn "ExpandContextTurnsCanonical(" internal/mcp/pipeline/` → `pipeline.go:183`（claude 臂）与
  `pipeline.go:216`（codex/all 臂）走同一实现。
- `git merge-base --is-ancestor eb4a462 develop` → 0（修复已在基线）。
- `go build ./...` → clean。
- `go test -count=1 ./internal/mcp/filters/...` → `ok github.com/yaleh/meta-cc/internal/mcp/filters`。
- `go test -count=1 -run 'TestMarkWindow|TestExpandContextTurns' -v ./internal/mcp/filters/` → 全部 PASS
  （含既有 11 个 `TestExpandContextTurns*` 用例，以及新增 `TestMarkWindow` 的 9 个子用例 +
  `TestMarkWindowAccumulates`）。
- 代码提交：`7565d28 refactor(filters): extract markWindow for the context-window clamp`。

## ADR-007 dark-axis record
- L_G duplication: window_clamp_implementations=1 call_sites=1 duplicate_window_loops=0 boundary_test_cases=9
- L_D docLines=0 addedLines=137 deletedLines=11 ratio=0.000 verdict=PASS (git diff --numstat develop...HEAD at 7565d28: 2 files, both `internal/mcp/filters/*.go`; no documentation path in the delta)

## Touches
- `internal/mcp/filters/filters.go`
- `internal/mcp/filters/context_canonical.go`
- `internal/mcp/filters/context_canonical_test.go`
- `tasks/gap-routine-architecture-analysis-dup-turn-window-expansion.md`