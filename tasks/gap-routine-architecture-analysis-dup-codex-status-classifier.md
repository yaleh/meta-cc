---
id: gap-routine-architecture-analysis-dup-codex-status-classifier
title: 'architecture-analysis: The 7-line body is byte-identical in two packages
  (switch over "", "completed", "success", "ok" returning false, default true),
  so a success status added for'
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
The 7-line body is byte-identical in two packages (switch over "", "completed", "success", "ok" returning false, default true), so a success status added for the codex provider must be edited in both places or provider and session-normalization disagree about which records are errors.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793208343085` · ts `2026-10-28T17:25:43.085Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`isErrorStatus`、`isCodexErrorStatus`
- 涉及文件：
- `internal/provider/codex/rollout.go:934`
- `internal/session/normalize.go:355`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Hoist one exported predicate (internal/provider/codex or internal/types) and have both call sites use it; AC: grep for the literal case list returns exactly one definition and go test ./internal/provider/... ./internal/session/... is green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-28T17:25:43.085Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-codex-status-classifier`（routine `architecture-analysis`，runId `architecture-analysis-1793208343085`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/rollout.go`
- `internal/session/normalize.go`
- `tasks/gap-routine-architecture-analysis-dup-codex-status-classifier.md`