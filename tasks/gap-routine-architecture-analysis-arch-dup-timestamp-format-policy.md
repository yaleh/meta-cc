---
id: gap-routine-architecture-analysis-arch-dup-timestamp-format-policy
title: "architecture-analysis: Five fallback timestamp parsers encode two
  divergent format sets (3 formats including RFC3339Nano in analysis/timeline
  and analyzer/timeline; 2 formats witho"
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
Five fallback timestamp parsers encode two divergent format sets (3 formats including RFC3339Nano in analysis/timeline and analyzer/timeline; 2 formats without Nano in errs twice and query/stats), so the same timestamp parses or is dropped depending on which tool path reads it.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794158973523` · ts `2026-11-08T17:29:33.523Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`parseEntryTimestamp`、`entryToTimestamp`、`AnalyzeErrors`、`AnalyzeErrorsStats`
- 涉及文件：
- `internal/analysis/timeline.go:153`
- `internal/analyzer/timeline/timeline.go:67`
- `internal/analyzer/errs/errors_analysis.go:53`
- `internal/analyzer/errs/errors_analysis.go:172`
- `internal/query/stats/stats.go:250`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move one ParseTimestamp helper into a shared package (e.g. internal/types) and repoint all five sites; AC: one format list, a cross-analyzer timestamp-parity test passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-08T17:29:33.523Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-dup-timestamp-format-policy`（routine `architecture-analysis`，runId `architecture-analysis-1794158973523`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analysis/timeline.go`
- `internal/analyzer/timeline/timeline.go`
- `internal/analyzer/errs/errors_analysis.go`
- `internal/query/stats/stats.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-timestamp-format-policy.md`