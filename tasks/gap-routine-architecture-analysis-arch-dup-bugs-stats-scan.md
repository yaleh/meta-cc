---
id: gap-routine-architecture-analysis-arch-dup-bugs-stats-scan
title: "architecture-analysis: Normalized-body scan: AnalyzeBugs (96 lines) and
  AnalyzeBugsStats (59 lines) share a 0.91-similarity error-to-success fix-pair
  scan loop (lines 49-77 vs 156-"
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
Normalized-body scan: AnalyzeBugs (96 lines) and AnalyzeBugsStats (59 lines) share a 0.91-similarity error-to-success fix-pair scan loop (lines 49-77 vs 156-183) differing only in example accumulation, so one pairing fix must land twice.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794158973523` · ts `2026-11-08T17:29:33.523Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`AnalyzeBugs`、`AnalyzeBugsStats`
- 涉及文件：
- `internal/analyzer/bugs/bugs_analysis.go:37`
- `internal/analyzer/bugs/bugs_analysis.go:133`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract the shared scan into one helper parameterized by an example collector (or project the full result for stats); AC: one scan implementation, go test ./internal/analyzer/bugs/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-08T17:29:33.523Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-dup-bugs-stats-scan`（routine `architecture-analysis`，runId `architecture-analysis-1794158973523`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/bugs/bugs_analysis.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-bugs-stats-scan.md`