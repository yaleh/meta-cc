---
id: gap-routine-architecture-analysis-arch-god-file-techdebt-single
title: "architecture-analysis: tech_debt.go is the package's only source file —
  534 lines (379 non-comment), 20 funcs, 7 types — holding four independent
  concerns: a per-language marker le"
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
tech_debt.go is the package's only source file — 534 lines (379 non-comment), 20 funcs, 7 types — holding four independent concerns: a per-language marker lexer with quote skipping, result aggregation/merge, session+filesystem analysis, and stats projection.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794331812318` · ts `2026-11-10T17:30:12.318Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`langSyntax`、`markerScanner`、`countLine`、`skipQuotedSpan`、`appendMarkerLabels`、`buildTechDebtResult`、`MergeTechDebtResults`、`GetTechDebt`、`ScanSourceDir`、`TechDebtResultStats`、`getFilePath`
- 涉及文件：
- `internal/analyzer/techdebt/tech_debt.go:77`
- `internal/analyzer/techdebt/tech_debt.go:135`
- `internal/analyzer/techdebt/tech_debt.go:156`
- `internal/analyzer/techdebt/tech_debt.go:229`
- `internal/analyzer/techdebt/tech_debt.go:283`
- `internal/analyzer/techdebt/tech_debt.go:339`
- `internal/analyzer/techdebt/tech_debt.go:438`
- `internal/analyzer/techdebt/tech_debt.go:493`
- `internal/analyzer/techdebt/tech_debt.go:525`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into marker_scan.go (langSyntax..appendMarkerLabels), result_merge.go (buildTechDebtResult, unionEstimatedFields, combineProvenance, MergeTechDebtResults), analyze.go (GetTechDebt, ScanSourceDir, getFilePath) and stats.go (TechDebtResultStats); AC: no file exceeds 250 non-comment lines and go test ./internal/analyzer/techdebt/... stays green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-10T17:30:12.318Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-techdebt-single`（routine `architecture-analysis`，runId `architecture-analysis-1794331812318`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/techdebt/tech_debt.go`
- `tasks/gap-routine-architecture-analysis-arch-god-file-techdebt-single.md`