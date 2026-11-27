---
id: gap-routine-architecture-analysis-arch-dup-errors-stats-timerange
title: "architecture-analysis: AnalyzeErrorsStats repeats AnalyzeErrors' 23-line
  entry timestamp-to-TimeRange block verbatim (lines 51-68 vs 170-187; pair
  similarity 0.859) plus the same e"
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
AnalyzeErrorsStats repeats AnalyzeErrors' 23-line entry timestamp-to-TimeRange block verbatim (lines 51-68 vs 170-187; pair similarity 0.859) plus the same error-classification loop, so a parse or classification fix must land twice.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794158973523` · ts `2026-11-08T17:29:33.523Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`AnalyzeErrors`、`AnalyzeErrorsStats`
- 涉及文件：
- `internal/analyzer/errs/errors_analysis.go:43`
- `internal/analyzer/errs/errors_analysis.go:164`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract entryTimeRange(entries) and one shared error-grouping scan; AC: each block exists once, go test ./internal/analyzer/errs/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-08T17:29:33.523Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-dup-errors-stats-timerange`（routine `architecture-analysis`，runId `architecture-analysis-1794158973523`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/errs/errors_analysis.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-errors-stats-timerange.md`