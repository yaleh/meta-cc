---
id: gap-routine-architecture-analysis-dup-signal-handler-preamble
title: "architecture-analysis: 4 of the 6 handlers in signals.go carry a
  byte-identical 13-line preamble
  (provider/limit/working_dir/include_subagents/session_id extraction plus
  time-range"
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
4 of the 6 handlers in signals.go carry a byte-identical 13-line preamble (provider/limit/working_dir/include_subagents/session_id extraction plus time-range parsing) differing only in the jqFilter literal, and the 3 content.go handlers repeat the same 11-param extraction block, so one new query parameter means 7 synchronized edits across two files.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793208343085` · ts `2026-10-28T17:25:43.085Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`HandleQueryTokenUsage`、`HandleQuerySystemErrors`、`HandleQueryFileSnapshots`、`HandleQueryTimestamps`、`HandleQueryUserMessages`、`HandleQueryConversationFlow`、`HandleQueryToolBlocks`
- 涉及文件：
- `internal/mcp/executor/queries/signals.go:170`
- `internal/mcp/executor/queries/signals.go:187`
- `internal/mcp/executor/queries/signals.go:204`
- `internal/mcp/executor/queries/signals.go:217`
- `internal/mcp/executor/queries/content.go:14`
- `internal/mcp/executor/queries/content.go:79`
- `internal/mcp/executor/queries/content.go:120`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract one dispatchSimpleQuery(e, scope, args, jqFilter) helper plus a shared param struct and make the 7 handlers delegate to it; AC: every handler body is at most 5 lines and go test ./internal/mcp/executor/... stays green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-28T17:25:43.085Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-signal-handler-preamble`（routine `architecture-analysis`，runId `architecture-analysis-1793208343085`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 处置
复核：`.quay/routine-findings.jsonl` 第 17 行确有该 finding（findingId `dup-signal-handler-preamble`，verdict `confirmed`，7 个 handler 各带一份 preamble 提取块）。

修掉（不是「已注意到」）：在 `internal/mcp/executor/queries/signals.go` 新增 `queryParams` + `parseQueryParams`，以及 `dispatchSimpleQuery`（provider-query 路径）和 `dispatchIndexedQuery`（content 的 indexed 路径）。7 个 handler 各自只剩 2–5 行委托；content 侧的 jq 管道构造下沉到 `userMessagesFilter` / `conversationFlowFilter` / `toolBlocksFilter`。新增一个查询参数只需改 `parseQueryParams` 一处。

- 行数实核（`grep -A6 '^func HandleQuery'`）：TokenUsage/SystemErrors/FileSnapshots/Timestamps = 2 行，ConversationFlow = 2 行，UserMessages/ToolBlocks = 5 行，全部 ≤5。
- 测试实核：`go build ./...` OK；`go test ./internal/mcp/executor/...` ok（1.9s）；`go test ./internal/mcp/...` 全绿；`go vet ./internal/mcp/executor/...` 无输出。
- 附带统一：`query_file_activity(type="snapshots")` 现在与其他 handler 一样解析并应用 since/until（此前传空 `ParsedTimeRange{}` 静默丢弃），这是同一 helper 化的直接结果。
- L_D duplication: target_handlers_with_own_preamble=0 (was 7; shared_extraction_sites=1, dispatchSimpleQuery=1, dispatchIndexedQuery=1)
- `dispatch.ProviderParam(args)` 实测：signals.go 6→3、content.go 3→0（`git show HEAD~1:` vs `HEAD`）；7 个目标 handler 的提取点 7→1（`parseQueryParams`）。

## Touches
- `internal/mcp/executor/queries/signals.go`
- `internal/mcp/executor/queries/content.go`
- `tasks/gap-routine-architecture-analysis-dup-signal-handler-preamble.md`