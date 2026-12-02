---
id: gap-routine-architecture-analysis-dup-filter-typed-collection-loops
title: "architecture-analysis: The two 11-line range/append loops are
  structurally identical modulo element type (types.ToolCall vs
  types.SessionEntry), so filtering semantics can diverge "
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
The two 11-line range/append loops are structurally identical modulo element type (types.ToolCall vs types.SessionEntry), so filtering semantics can diverge between the two ApplyFilter dispatch branches.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796171107276` · ts `2026-12-02T00:25:07.276Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`filterToolCalls`、`filterSessionEntries`
- 涉及文件：
- `internal/filter/filter.go:74`
- `internal/filter/filter.go:107`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Introduce a generic filterSlice[T any](items []T, keep func(T) bool) []T and pass matchesToolCall / matchesSessionEntry; AC: one loop body remains and go test ./internal/filter/... is green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-02T00:25:07.276Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-filter-typed-collection-loops`（routine `architecture-analysis`，runId `architecture-analysis-1796171107276`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/filter/filter.go`
- `tasks/gap-routine-architecture-analysis-dup-filter-typed-collection-loops.md`