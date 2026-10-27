---
id: gap-routine-architecture-analysis-god-package-mcp-executor
title: "architecture-analysis: internal/mcp/executor is 1,865 non-test LOC in 11
  files with 73 funcs/methods, fan-in 1 and the repository's highest fan-out (16
  internal packages), mixing t"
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
internal/mcp/executor is 1,865 non-test LOC in 11 files with 73 funcs/methods, fan-in 1 and the repository's highest fan-out (16 internal packages), mixing tool dispatch, session-metadata filtering, convenience queries, provider query/fallback, analysis handlers and parameter coercion.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793090292034` · ts `2026-10-27T08:38:12.034Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ToolExecutor`、`ExecuteTool`、`handleQuerySessions`、`handleQueryTools`、`ExecuteQueryForProvider`、`handleQuerySessionContent`、`GetStringParam`
- 涉及文件：
- `internal/mcp/executor/executor.go:22`
- `internal/mcp/executor/handlers.go:28`
- `internal/mcp/executor/query_sessions_handler.go:58`
- `internal/mcp/executor/provider_query.go:17`
- `internal/mcp/executor/consolidated_handlers.go:40`
- `internal/mcp/executor/params.go:19`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Split per tool family (query_sessions, convenience queries, provider query, analysis) behind the existing SpecialToolHandler registry; AC: no file exceeds 400 lines, package fan-out is <=10, and go test ./internal/mcp/executor/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-27T08:38:12.034Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-mcp-executor`（routine `architecture-analysis`，runId `architecture-analysis-1793090292034`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/executor.go`
- `internal/mcp/executor/handlers.go`
- `internal/mcp/executor/query_sessions_handler.go`
- `internal/mcp/executor/provider_query.go`
- `internal/mcp/executor/consolidated_handlers.go`
- `internal/mcp/executor/params.go`
- `tasks/gap-routine-architecture-analysis-god-package-mcp-executor.md`