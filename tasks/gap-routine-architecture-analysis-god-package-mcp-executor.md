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
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-mcp-executor`（routine `architecture-analysis`，runId `architecture-analysis-1793090292034`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Disposition
- 复核：finding 属实 —— 拆分前 `internal/mcp/executor` 非测试代码 1,865 行 / 11 文件 / 73 funcs，fan-in 1，内部包扇出 16。已修掉。
- 修法：按 tool family 拆成 6 个子包，注册表（`registerHandler` / `registerQueryHandler`）留在 executor，executor 实现 `dispatch.Dispatcher`，原有 handler 名保留为薄包装以继续跑既有测试：
  - `internal/mcp/executor/dispatch` —— 叶子契约包：`Dispatcher`、handler 类型、参数强制、pipeline/response/metrics/jq 管线
  - `internal/mcp/executor/querysessions` —— query_sessions 列表/过滤/lineage
  - `internal/mcp/executor/providerquery` —— provider 查询、fallback、indexed content
  - `internal/mcp/executor/queries` —— consolidated content/signal 便捷查询
  - `internal/mcp/executor/analysistools` —— analysis 支撑的工具
  - `internal/mcp/executor/sessiontools` —— session directory / two-stage query 工具
- 验收读数（worktree `gap-routine-architecture-analysis-god-package-mcp-executor`，2026-10-27）：
  - 单个非测试文件最大行数：353（`internal/mcp/executor/providerquery/provider_query.go`；拆分前最大 510）≤400
  - 包扇出（内部包）：16 → 10 ≤10，命令 `go list -f '{{join .Imports "\n"}}' ./internal/mcp/executor | grep -c 'github.com/yaleh/meta-cc/internal'`
  - executor 顶层非测试行数：1,865 → 586；整棵 executor 非测试代码 2,326 行 / 26 文件
  - `go build ./...` 通过；`go test ./internal/mcp/executor/...` 通过；`go test -short ./...` 全绿
  - DIR-045 静态 schema 门 `TestSchemaParamsAreWired` 已教会扫描新子包（`internal/mcp/tools/schema_param_wiring_test.go`），否则搬迁后的参数读取会被误判为未接线；`dispatch.ParseTimeRange` 因该门按裸函数名建图与 `mcquery.ParseTimeRange` 重名，改名为 `ParseTimeRangeFromArgs`
- L_G internal/mcp/executor: internalFanOut=10 maxFileLines=353 subpackages=6 nonTestLOC=2326

## Touches
- `internal/mcp/executor/executor.go`
- `internal/mcp/executor/handler.go`
- `internal/mcp/executor/handlers.go`
- `internal/mcp/executor/params.go`
- `internal/mcp/executor/query_sessions_handler.go`
- `internal/mcp/executor/provider_query.go`
- `internal/mcp/executor/consolidated_handlers.go`
- `internal/mcp/executor/analysis_handlers.go`
- `internal/mcp/executor/edit_sequences_handler.go`
- `internal/mcp/executor/query_handlers.go`
- `internal/mcp/executor/dispatch/dispatch.go` (new)
- `internal/mcp/executor/dispatch/params.go` (new)
- `internal/mcp/executor/dispatch/pipeline.go` (new)
- `internal/mcp/executor/dispatch/metrics.go` (new)
- `internal/mcp/executor/dispatch/jq.go` (new)
- `internal/mcp/executor/dispatch/analyzer.go` (new)
- `internal/mcp/executor/querysessions/sessions.go` (new)
- `internal/mcp/executor/querysessions/entry.go` (new)
- `internal/mcp/executor/querysessions/filter.go` (new)
- `internal/mcp/executor/querysessions/lineage.go` (new)
- `internal/mcp/executor/providerquery/provider_query.go` (new)
- `internal/mcp/executor/queries/content.go` (new)
- `internal/mcp/executor/queries/signals.go` (new)
- `internal/mcp/executor/analysistools/handlers.go` (new)
- `internal/mcp/executor/sessiontools/session_tools.go` (new)
- `internal/mcp/tools/schema_param_wiring_test.go`
- `tasks/gap-routine-architecture-analysis-god-package-mcp-executor.md`