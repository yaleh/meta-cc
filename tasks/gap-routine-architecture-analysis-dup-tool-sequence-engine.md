---
id: gap-routine-architecture-analysis-dup-tool-sequence-engine
title: "architecture-analysis: Two tool-sequence engines exist and neither is
  reachable from production: query/sequences (289 LOC, fan-in 0) has no
  importer, and analyzer/session/sequences"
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
Two tool-sequence engines exist and neither is reachable from production: query/sequences (289 LOC, fan-in 0) has no importer, and analyzer/session/sequences.go is reachable only via facade.DetectToolSequences, which no non-test caller invokes; the copies have diverged (query honors BuiltinTools and resolves per-turn timestamps, analyzer keeps File/Command and accumulates every timestamped entry for each occurrence).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793090292034` · ts `2026-10-27T08:38:12.034Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildToolSequenceQuery`、`DetectToolSequences`、`extractToolCallsWithTurns`、`findAllSequences`、`calculateSequenceTimeSpan`
- 涉及文件：
- `internal/query/sequences/sequences.go:49`
- `internal/analyzer/session/sequences.go:40`
- `internal/analyzer/session/sequences.go:59`
- `internal/analyzer/session/sequences.go:147`
- `internal/analyzer/facade.go:204`
- kind：`duplication`
- verdict：`divergent-implementation`

## Requested action
Keep exactly one engine (delete query/sequences, and either wire or delete facade.DetectToolSequences); AC: one sequence implementation is reachable from the MCP tool surface and a shared table test asserts identical pattern/occurrence/time-span output.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-27T08:38:12.034Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-tool-sequence-engine`（routine `architecture-analysis`，runId `architecture-analysis-1793090292034`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/sequences/sequences.go`
- `internal/analyzer/session/sequences.go`
- `internal/analyzer/facade.go`
- `tasks/gap-routine-architecture-analysis-dup-tool-sequence-engine.md`