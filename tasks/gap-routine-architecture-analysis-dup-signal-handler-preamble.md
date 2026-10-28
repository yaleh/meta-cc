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
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-signal-handler-preamble`（routine `architecture-analysis`，runId `architecture-analysis-1793208343085`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/queries/signals.go`
- `internal/mcp/executor/queries/content.go`
- `tasks/gap-routine-architecture-analysis-dup-signal-handler-preamble.md`