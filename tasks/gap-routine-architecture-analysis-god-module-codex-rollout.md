---
id: gap-routine-architecture-analysis-god-module-codex-rollout
title: "architecture-analysis: rollout.go is 950 lines with 32 func declarations
  and a 16-method turnBuilder (archguard summary methodCount=16); applyLegacy
  alone is 201 lines, inside the "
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
rollout.go is 950 lines with 32 func declarations and a 16-method turnBuilder (archguard summary methodCount=16); applyLegacy alone is 201 lines, inside the repo's largest package (internal/provider/codex: 2554 non-test LOC, 8 files, 43 funcs, 56 methods) that also owns listing dispatch and the sqlite backend.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793726857206` · ts `2026-11-03T17:27:37.206Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`applyLegacy`、`turnBuilder`、`applyNew`、`projectLegacyFields`
- 涉及文件：
- `internal/provider/codex/rollout.go:482`
- `internal/provider/codex/rollout.go:289`
- `internal/provider/codex/rollout.go:802`
- kind：`god-module`
- verdict：`confirmed`

## Requested action
Move rollout parsing into internal/provider/codex/rollout mirroring the existing appserver subpackage and split applyLegacy into per-event-type handlers; AC: no rollout file >400 lines, applyLegacy <=50 lines, go test ./internal/provider/codex/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-03T17:27:37.206Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-module-codex-rollout`（routine `architecture-analysis`，runId `architecture-analysis-1793726857206`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/rollout.go`
- `tasks/gap-routine-architecture-analysis-god-module-codex-rollout.md`