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
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-turn-window-expansion`（routine `architecture-analysis`，runId `architecture-analysis-1794504630752`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/filters/filters.go`
- `internal/mcp/filters/context_canonical.go`
- `tasks/gap-routine-architecture-analysis-dup-turn-window-expansion.md`