---
id: gap-routine-architecture-analysis-god-function-handle-query-sessions
title: "architecture-analysis: HandleQuerySessions spans 224 lines (97-320) and
  inlines three provider arms — codex:158-211, agy:216-270, claude:272-312 —
  each repeating availability check"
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
HandleQuerySessions spans 224 lines (97-320) and inlines three provider arms — codex:158-211, agy:216-270, claude:272-312 — each repeating availability check, bounded-vs-unbounded listing selection, per-provider filter application, warning folding and reduceForScope, on top of boundary normalization (physical-path + worktree-attribution branching at 144-176); the three arms are clean extraction seams.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1797179284597` · ts `2026-12-13T16:28:04.597Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- concept_key：`architecture-analysis|god-function-handle-query-sessions`
- 观测符号：`HandleQuerySessions`、`listSessions`、`fetchSessionsBounded`、`reduceForScope`、`filterWithinProject`
- 涉及文件：
- `internal/mcp/executor/querysessions/sessions.go:97`
- kind：`god-function`
- verdict：`confirmed`

## Requested action
Extract per-provider helpers listCodexSessions/listAgySessions/listClaudeSessions returning (sessions, warnings) and leave HandleQuerySessions with argument normalization + merge/sort/limit; AC: HandleQuerySessions <= ~80 lines, go test ./internal/mcp/executor/... and ./internal/mcp/... pass, warning text unchanged.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `architecture-analysis|god-function-handle-query-sessions` 不再以同一 concept_key 复发（同 routine + concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-13T16:28:04.597Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-function-handle-query-sessions`（routine `architecture-analysis`，runId `architecture-analysis-1797179284597`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Resolution
- 已修掉：`HandleQuerySessions` 的三个 provider 分支抽取为 `listCodexSessions` / `listAgySessions` / `listClaudeSessions`（各返回 `(sessions, warnings)`，Claude 额外返回 `error`），主函数只保留参数归一化 + 合并/排序/limit。
- 可核读数（行数）：`awk '/^func HandleQuerySessions/{s=NR} s&&/^}/{print NR-s+1; exit}' internal/mcp/executor/querysessions/sessions.go` ⇒ 72（原 224）。
- 可核测试：`go test ./internal/mcp/executor/... ./internal/mcp/...` 全绿；warning 文本逐字保留（`provider codex: ...` / `provider agy: ...` / `provider claude: ...`）。

## Dark Axis (ADR-007)
- L_G internal/mcp/executor/querysessions: HandleQuerySessions_lines=72

## Touches
- `internal/mcp/executor/querysessions/sessions.go`
- `tasks/gap-routine-architecture-analysis-god-function-handle-query-sessions.md`
