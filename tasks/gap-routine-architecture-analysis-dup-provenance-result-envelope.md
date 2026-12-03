---
id: gap-routine-architecture-analysis-dup-provenance-result-envelope
title: "architecture-analysis: The ADR-007 provenance block (DataSource
  provenance.DataSource with json tag data_source, EstimatedFields []string with
  tag estimated_fields,omitempty, Warni"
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
The ADR-007 provenance block (DataSource provenance.DataSource with json tag data_source, EstimatedFields []string with tag estimated_fields,omitempty, Warnings []string with tag warnings,omitempty, plus the identical DIR-018 comment) is declared verbatim 12 times in 12 result structs across 8 packages, so a provenance or JSON-contract change must be applied in all 12 places or the result shapes silently diverge.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796257519470` · ts `2026-12-03T00:25:19.470Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BugAnalysisResult`、`BugAnalysisStats`、`bugAnalysisView`、`EditSequencesResult`、`ErrorAnalysisResult`、`ErrorAnalysisStats`、`QualityScanResult`、`TechDebtResult`、`TechDebtStats`、`TimelineResult`、`TimelineStats`、`WorkPatternsResult`
- 涉及文件：
- `internal/analyzer/bugs/bugs_analysis.go:28`
- `internal/analyzer/bugs/bugs_analysis.go:148`
- `internal/analyzer/errs/errors_analysis.go:35`
- `internal/analyzer/errs/errors_analysis.go:189`
- `internal/analyzer/quality/quality_analysis.go:40`
- `internal/analyzer/techdebt/tech_debt.go:61`
- `internal/analyzer/techdebt/stats.go:18`
- `internal/analyzer/timeline/timeline.go:28`
- `internal/analyzer/timeline/timeline.go:41`
- `internal/analyzer/editseq/edit_sequences.go:82`
- `internal/analyzer/workpatterns/work_patterns.go:30`
- `internal/analysis/bugs.go:84`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract a shared provenance.Envelope struct (DataSource, EstimatedFields, Warnings) in internal/analyzer/provenance and embed it anonymously in the 12 result structs, updating the ~15 composite-literal sites; AC: grep over internal/ finds exactly one EstimatedFields []string definition, go build ./... and go test ./... are green, and a golden JSON assertion on AnalyzeBugs and GetTimeline shows data_source/estimated_fields/warnings keys unchanged.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-03T00:25:19.470Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-provenance-result-envelope`（routine `architecture-analysis`，runId `architecture-analysis-1796257519470`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/bugs/bugs_analysis.go`
- `internal/analyzer/errs/errors_analysis.go`
- `internal/analyzer/quality/quality_analysis.go`
- `internal/analyzer/techdebt/tech_debt.go`
- `internal/analyzer/techdebt/stats.go`
- `internal/analyzer/techdebt/result_merge.go`
- `internal/analyzer/timeline/timeline.go`
- `internal/analyzer/editseq/edit_sequences.go`
- `internal/analyzer/workpatterns/work_patterns.go`
- `internal/analyzer/data_source.go`
- `internal/analyzer/provenance/envelope.go`
- `internal/analyzer/provenance_enforcement_test.go`
- `internal/analyzer/techdebt/result_merge_test.go`
- `internal/analysis/bugs.go`
- `tasks/gap-routine-architecture-analysis-dup-provenance-result-envelope.md`

## Dark Axis
- 该轴仍暗,理由:本任务只做结构去重（12 处 provenance 定义收敛为 1 处），不产出 L_D/L_G 数值读数；验证走 go build ./...、go test ./internal/... 与 JSON golden 断言。
