---
id: gap-routine-architecture-analysis-dead-query-builder-api
title: "architecture-analysis: RunUserMessagesQuery (192 non-test LOC) and
  RunToolsQuery (plus 7 helpers) have no non-test caller outside
  internal/query's facade, and the facade wrappers a"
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
RunUserMessagesQuery (192 non-test LOC) and RunToolsQuery (plus 7 helpers) have no non-test caller outside internal/query's facade, and the facade wrappers at reexport.go:47/53 are called only from tests since the query_tools/query_user_messages MCP tools were removed; SessionLoader/query-option types (57 LOC) exist only to feed this dead API, so ~400 non-test LOC is reachable only from tests.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796603188289` · ts `2026-12-07T00:26:28.289Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`RunUserMessagesQuery`、`RunToolsQuery`、`SessionLoader`、`UserMessagesQueryOptions`、`ToolsQueryOptions`
- 涉及文件：
- `internal/query/resources/messages.go:15`
- `internal/query/resources/tools.go:14`
- `internal/query/reexport.go:47`
- `internal/types/query_options.go:3`
- `internal/types/loader.go:3`
- kind：`dead-code`
- verdict：`confirmed`

## Requested action
Delete messages.go and the RunToolsQuery path in tools.go (keep FilterToolCalls, live via query/stats.AnalyzeTimeSeries), the matching re-exports, and the now-unused types; AC: grep for RunToolsQuery|RunUserMessagesQuery|SessionLoader over non-test cmd/internal is empty (or each has >=1 non-test caller), go build ./... and go test ./... pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-07T00:26:28.289Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dead-query-builder-api`（routine `architecture-analysis`，runId `architecture-analysis-1796603188289`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 验证记录
- `grep -rnE "RunToolsQuery|RunUserMessagesQuery|SessionLoader" cmd internal --include="*.go" | grep -v "_test.go"` → 空（无命中）。
- `grep -rnE "ToolsQueryOptions|UserMessagesQueryOptions|ContextEntry|types\.UserMessage" cmd internal --include="*.go" | grep -v "_test.go"` → 空。
- `go build ./...` → 通过。
- `go vet ./internal/query/... ./internal/types/...` → 通过。
- `go test ./internal/query/... ./internal/types/... ./internal/analysis/...` → 全部 ok；全量 `go test ./...` 由 fan-in suite 执行。
- 删除 `internal/query/resources/messages.go`、`internal/types/loader.go`、tools.go 中 `RunToolsQuery` 及其 helper；保留 `FilterToolCalls`（`internal/query/stats/stats_helpers.go:17` 在用）与 `internal/types.TimeRange`（`internal/analyzer/errs` 在用）。

## 暗轴记录（ADR-007）
该轴仍暗,理由:本任务仅删除 internal/query 的死 API，未产出新的依赖图/重复度读数

## Touches
- `internal/query/resources/messages.go`
- `internal/query/resources/tools.go`
- `internal/query/reexport.go`
- `internal/types/query_options.go`
- `internal/types/loader.go`
- `internal/query/resources/resources_test.go`
- `internal/query/resources/tools_internal_test.go`
- `internal/query/reexport_test.go`
- `tasks/gap-routine-architecture-analysis-dead-query-builder-api.md`
