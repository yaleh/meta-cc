---
id: gap-routine-architecture-analysis-arch-god-file-claude-provider
title: "architecture-analysis: provider.go is 462 lines (290 non-comment) with
  20 funcs mixing the provider interface implementation, filesystem discovery
  (findSessionFile), path/UUID heur"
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
provider.go is 462 lines (290 non-comment) with 20 funcs mixing the provider interface implementation, filesystem discovery (findSessionFile), path/UUID heuristics, JSONL parsing and session/usage/model projection, while the only sibling source file turns.go is 157 lines.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794331812318` · ts `2026-11-10T17:30:12.318Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Provider.ListSessions`、`Provider.LoadTurns`、`Provider.findSessionFile`、`SessionFromFile`、`subagentPathInfo`、`looksLikeSessionUUID`、`sessionFromEntries`、`sessionIDFor`、`parseClaudeEntries`、`extractClaudeUsage`、`messageModel`
- 涉及文件：
- `internal/provider/claude/provider.go:95`
- `internal/provider/claude/provider.go:137`
- `internal/provider/claude/provider.go:200`
- `internal/provider/claude/provider.go:256`
- `internal/provider/claude/provider.go:301`
- `internal/provider/claude/provider.go:348`
- `internal/provider/claude/provider.go:395`
- `internal/provider/claude/provider.go:408`
- `internal/provider/claude/provider.go:435`
- `internal/provider/claude/provider.go:457`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split provider.go into discover.go (findSessionFile, subagentPathInfo, looksLikeSessionUUID), parse.go (parseClaudeEntries, sessionFromEntries, sessionIDFor) and usage.go (extractClaudeUsage, intFromMap, messageModel); AC: no file exceeds 250 non-comment lines and go test ./internal/provider/claude/... stays green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-10T17:30:12.318Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-claude-provider`（routine `architecture-analysis`，runId `architecture-analysis-1794331812318`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/claude/provider.go`
- `tasks/gap-routine-architecture-analysis-arch-god-file-claude-provider.md`