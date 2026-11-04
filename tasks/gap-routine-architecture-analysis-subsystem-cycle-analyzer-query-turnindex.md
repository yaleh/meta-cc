---
id: gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex
title: "architecture-analysis: Subsystem SCC internal/analyzer <->
  internal/query: 4 analyzer files import internal/query/turnindex (1 file, 2
  funcs) while query/files, query/stats, query/"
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
Subsystem SCC internal/analyzer <-> internal/query: 4 analyzer files import internal/query/turnindex (1 file, 2 funcs) while query/files, query/stats, query/context and query/signals import internal/analyzer; the back-edge exists only because turnindex is parked under query.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793813276394` · ts `2026-11-04T17:27:56.394Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildTurnIndex`、`DetectFileChurn`、`CalculateStats`、`BuildContextQuery`
- 涉及文件：
- `internal/analyzer/session/idle.go:6`
- `internal/analyzer/session/churn.go:6`
- `internal/analyzer/session/sequences.go:9`
- `internal/analyzer/workpatterns/work_patterns.go:8`
- `internal/query/files/file_churn.go:4`
- `internal/query/stats/stats_helpers.go:6`
- kind：`cycle`
- verdict：`confirmed`

## Requested action
Promote internal/query/turnindex to a neutral top-level internal/turnindex; AC: `go list -deps ./internal/analyzer | grep internal/query` is empty and `go test ./...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-04T17:27:56.394Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `subsystem-cycle-analyzer-query-turnindex`（routine `architecture-analysis`，runId `architecture-analysis-1793813276394`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/session/idle.go`
- `internal/analyzer/session/churn.go`
- `internal/analyzer/session/sequences.go`
- `internal/analyzer/workpatterns/work_patterns.go`
- `internal/query/files/file_churn.go`
- `internal/query/stats/stats_helpers.go`
- `tasks/gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex.md`