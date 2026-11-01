---
id: gap-routine-architecture-analysis-god-object-analysis-service
title: "architecture-analysis: One 992-line file / single Service type owns 8
  unrelated analysis entry points plus provider and session loading; AnalyzeBugs
  spans 203 lines, loadProviderDa"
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
One 992-line file / single Service type owns 8 unrelated analysis entry points plus provider and session loading; AnalyzeBugs spans 203 lines, loadProviderData 181, loadData 104.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793554027239` · ts `2026-11-01T17:27:07.239Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Service`、`loadData`、`loadProviderData`、`AnalyzeBugs`、`AnalyzeErrors`、`GetTimeline`、`GetTechDebt`、`QueryToolSequences`
- 涉及文件：
- `internal/analysis/service.go:52`
- `internal/analysis/service.go:98`
- `internal/analysis/service.go:202`
- `internal/analysis/service.go:383`
- `internal/analysis/service.go:586`
- `internal/analysis/service.go:687`
- `internal/analysis/service.go:840`
- kind：`god-object`
- verdict：`god-object`

## Requested action
Extract provider/session loading into a loader type and one handler file per analysis family; AC: service.go <=300 lines, no method >100 lines, go test ./internal/analysis/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-01T17:27:07.239Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-object-analysis-service`（routine `architecture-analysis`，runId `architecture-analysis-1793554027239`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analysis/service.go`
- `tasks/gap-routine-architecture-analysis-god-object-analysis-service.md`