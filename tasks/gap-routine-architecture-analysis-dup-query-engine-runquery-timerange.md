---
id: gap-routine-architecture-analysis-dup-query-engine-runquery-timerange
title: "architecture-analysis: 0.988 normalized-token similarity over 85/87
  tokens and 6 statements each; the bodies differ only in StreamFiles vs
  StreamFilesWithTimeRange while both repea"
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
0.988 normalized-token similarity over 85/87 tokens and 6 statements each; the bodies differ only in StreamFiles vs StreamFilesWithTimeRange while both repeat BuildExpression, CompileExpression and the transform-all-null warning (whose literal is also duplicated at internal/query/engine/stage2.go:115).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796603188289` · ts `2026-12-07T00:26:28.289Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`RunQuery`、`RunQueryWithTimeRange`
- 涉及文件：
- `internal/mcp/query/engine/query.go:266`
- `internal/mcp/query/engine/query.go:280`
- kind：`duplication`
- verdict：`duplicate`

## Requested action
Fold both bodies into a private runQueryCore(ctx, files, filter, transform, limit, tr *ParsedTimeRange) and delegate from the two JQRunner methods; AC: exactly one BuildExpression/CompileExpression/transformAllNullWarning block in query.go, a table test proves both exported paths emit the warning, go test ./internal/mcp/query/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-07T00:26:28.289Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-query-engine-runquery-timerange`（routine `architecture-analysis`，runId `architecture-analysis-1796603188289`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/engine/query.go`
- `tasks/gap-routine-architecture-analysis-dup-query-engine-runquery-timerange.md`