---
id: gap-routine-architecture-analysis-dup-context-expansion-window
title: "architecture-analysis: Two ~160-line implementations of the same
  group-by-session / +/-N window / overlap-merge / compact-summary-exclusion
  algorithm (155 and 167 lines, normalized"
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
Two ~160-line implementations of the same group-by-session / +/-N window / overlap-merge / compact-summary-exclusion algorithm (155 and 167 lines, normalized bodies ~2.7k vs ~2.9k chars) are both reachable: pipeline.go:122 sends provider=claude through ExpandContextTurns (uuid matching, hard error on load failure) while pipeline.go:186 sends provider=codex/all - including Claude records - through ExpandContextTurnsCanonical (session_id+seq matching, retain-matches-with-warning), so the same Claude history can yield different context windows depending on the provider argument and any window fix must be applied twice.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793986120879` · ts `2026-11-06T17:28:40.879Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ExpandContextTurns`、`ExpandContextTurnsCanonical`、`expandProviderContext`
- 涉及文件：
- `internal/mcp/filters/filters.go:200`
- `internal/mcp/filters/context_canonical.go:74`
- `internal/mcp/pipeline/pipeline.go:122`
- `internal/mcp/pipeline/pipeline.go:186`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Route the claude branch through ExpandContextTurnsCanonical with a Claude SessionRecordLoader and delete ExpandContextTurns, or add a provider-parity test pinning both paths; AC: provider=claude and provider=all return identical context:false/true windows for the same history and all filters/pipeline tests pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-06T17:28:40.879Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-context-expansion-window`（routine `architecture-analysis`，runId `architecture-analysis-1793986120879`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/filters/filters.go`
- `internal/mcp/filters/context_canonical.go`
- `internal/mcp/pipeline/pipeline.go`
- `tasks/gap-routine-architecture-analysis-dup-context-expansion-window.md`