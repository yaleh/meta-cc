---
id: gap-routine-architecture-analysis-god-package-analyzer
title: "architecture-analysis: internal/analyzer is 2884 non-test LOC in 17
  files with 58 functions and 43 structs, tripping every god-package threshold
  (files>=10, funcs>=40, structs>=15)"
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
internal/analyzer is 2884 non-test LOC in 17 files with 58 functions and 43 structs, tripping every god-package threshold (files>=10, funcs>=40, structs>=15), and hosts at least eight unrelated analysis domains behind no internal package boundary.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793003869299` · ts `2026-10-26T08:37:49.299Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`GetTechDebt`、`ScanSourceDir`、`BuildEditSequences`、`AnalyzeBugs`、`AnalyzeErrors`、`QualityScan`、`GetTimeline`、`GetWorkPatterns`、`DetectFileChurn`、`DetectIdlePeriods`
- 涉及文件：
- `internal/analyzer/interfaces.go:6`
- `internal/analyzer/tech_debt.go:282`
- `internal/analyzer/edit_sequences.go:172`
- `internal/analyzer/bugs_analysis.go:35`
- `internal/analyzer/errors_analysis.go:42`
- `internal/analyzer/timeline.go:98`
- `internal/analyzer/work_patterns.go:36`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Extract domains one at a time into internal/analyzer/<domain> subpackages behind the existing interfaces.go contracts, starting with techdebt (533 lines); AC: each subpackage has its own go test target and internal/analyzer keeps only facade and interface code.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-26T08:37:49.299Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-analyzer`（routine `architecture-analysis`，runId `architecture-analysis-1793003869299`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/interfaces.go`
- `internal/analyzer/tech_debt.go`
- `internal/analyzer/edit_sequences.go`
- `internal/analyzer/bugs_analysis.go`
- `internal/analyzer/errors_analysis.go`
- `internal/analyzer/timeline.go`
- `internal/analyzer/work_patterns.go`
- `tasks/gap-routine-architecture-analysis-god-package-analyzer.md`