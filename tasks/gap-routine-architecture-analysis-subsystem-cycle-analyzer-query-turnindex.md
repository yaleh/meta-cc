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

## Disposition
已修掉（不是「已注意到」，也不是报告项）。把中性的 turn-index 助手从 `internal/query/turnindex` 提升到顶层 `internal/turnindex`（`git mv` 保留历史），同步更新全部 import 方：analyzer 侧 4 个文件（`session/idle.go`、`session/churn.go`、`session/sequences.go`、`workpatterns/work_patterns.go`）与 query 侧 5 个文件（`context/context.go`、`context/context_test.go`、`files/file_access.go`、`projectstate/project_state.go`、`prompts/prompts.go`）。回边消失后 analyzer 对 `internal/query` 的依赖为零，SCC 不再成立。

finding 里列出的 `internal/query/files/file_churn.go`、`internal/query/stats/stats_helpers.go` 是 query→analyzer 的正向边，修复不需要改它们，故从 Touches 中移除。

实测读数（worktree 分支 `task/gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex`，实现提交 `ecc54df`）：
- `go list -deps ./internal/analyzer | grep -c internal/query` → `0`（grep 退出码 1，无匹配；即 AC 判据）
- `go test ./...` → 退出码 `0`，73 个包 ok / no test files，无 FAIL
- query 侧仍 `import internal/analyzer` 的包：`4` 个（context/files/signals/stats）；反向边为 `0`，故不再成环
- L_G archguard: analyzer→query deps=0, cycle-edges=0, importers-updated=9

DoD 第二项：本任务由派发链 worker 执行修复，例程只立案、未代跑产出者。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `subsystem-cycle-analyzer-query-turnindex`（routine `architecture-analysis`，runId `architecture-analysis-1793813276394`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/turnindex/turnindex.go` (new)
- `internal/turnindex/turnindex_test.go` (new)
- `internal/analyzer/session/churn.go`
- `internal/analyzer/session/idle.go`
- `internal/analyzer/session/sequences.go`
- `internal/analyzer/workpatterns/work_patterns.go`
- `internal/query/context/context.go`
- `internal/query/context/context_test.go`
- `internal/query/files/file_access.go`
- `internal/query/projectstate/project_state.go`
- `internal/query/prompts/prompts.go`
- `tasks/gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex.md`