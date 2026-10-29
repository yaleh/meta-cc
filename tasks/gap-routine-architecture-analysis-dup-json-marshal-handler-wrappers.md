---
id: gap-routine-architecture-analysis-dup-json-marshal-handler-wrappers
title: "architecture-analysis: Four handlers (23-33, 36-46, 49-59, 62-72) are
  structurally identical 10-line delegate wrappers (call mcquery.HandleX,
  json.Marshal, wrap 'failed to marshal "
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
Four handlers (23-33, 36-46, 49-59, 62-72) are structurally identical 10-line delegate wrappers (call mcquery.HandleX, json.Marshal, wrap 'failed to marshal result'); ~30 lines savable. AC: one generic helper, handlers collapse to a single return.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793294762773` · ts `2026-10-29T17:26:02.773Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`HandleGetSessionDirectory`、`HandleInspectSessionFiles`、`HandleExecuteStage2Query`、`HandleGetSessionMetadata`
- 涉及文件：
- `internal/mcp/executor/sessiontools/session_tools.go:23`
- `internal/mcp/executor/sessiontools/session_tools.go:36`
- `internal/mcp/executor/sessiontools/session_tools.go:49`
- `internal/mcp/executor/sessiontools/session_tools.go:62`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Add marshalQueryResult(result any, err error) (string,error) and collapse each handler to one line.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-29T17:26:02.773Z

## 处置（worker 复核）
- 复核结论：finding 属实。develop 版 `session_tools.go` 中 `json.Marshal(result)` 与 `failed to marshal result` 各出现 4 次，四个 handler 逐字相同。
- 处置：已修。新增 `marshalQueryResult(result any, err error) (string, error)`，四个 handler 收敛为单行 `return marshalQueryResult(mcquery.HandleX(ctx, params))`；delegate error 原样透传，marshal 失败仍包裹为 `failed to marshal result`。
- 验证：`go build ./...` 与 `go vet ./internal/mcp/executor/sessiontools/` 无输出；`go test ./internal/mcp/executor/sessiontools/ -count=1`、`go test ./internal/mcp/executor/... -count=1` 全绿。新增 `session_tools_test.go` 覆盖 delegate error 透传、marshal 失败包裹、正常 JSON 编码。
- L_D sessiontools: marshal_sites_before=4 marshal_sites_after=1 duplicate_wrap_blocks_after=1

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-json-marshal-handler-wrappers`（routine `architecture-analysis`，runId `architecture-analysis-1793294762773`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/sessiontools/session_tools.go`
- `internal/mcp/executor/sessiontools/session_tools_test.go`
- `tasks/gap-routine-architecture-analysis-dup-json-marshal-handler-wrappers.md`