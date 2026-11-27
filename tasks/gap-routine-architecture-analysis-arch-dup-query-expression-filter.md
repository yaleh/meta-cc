---
id: gap-routine-architecture-analysis-arch-dup-query-expression-filter
title: "architecture-analysis: applyExpressionFilter (tools.go:63-80) and
  AnalyzeTimeSeries (stats_helpers.go:28-45) contain the same 18-line
  record-map{f tool,status,uuid,error}+expr.Eval"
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
applyExpressionFilter (tools.go:63-80) and AnalyzeTimeSeries (stats_helpers.go:28-45) contain the same 18-line record-map{f tool,status,uuid,error}+expr.Evaluate loop, and stats already imports resources for ErrFilterInvalid, so no import constraint justifies the copy.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794418221808` · ts `2026-11-11T17:30:21.808Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`applyExpressionFilter`、`AnalyzeTimeSeries`
- 涉及文件：
- `internal/query/resources/tools.go:53`
- `internal/query/stats/stats_helpers.go:19`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Export one FilterToolCalls(toolCalls, expression) helper in resources and have AnalyzeTimeSeries call it; AC: a single Evaluate loop exists repo-wide and go test ./internal/query/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-11T17:30:21.808Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-dup-query-expression-filter`（routine `architecture-analysis`，runId `architecture-analysis-1794418221808`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/resources/tools.go`
- `internal/query/stats/stats_helpers.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-query-expression-filter.md`