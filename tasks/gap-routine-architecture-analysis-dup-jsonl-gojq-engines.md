---
id: gap-routine-architecture-analysis-dup-jsonl-gojq-engines
title: "architecture-analysis: Two reachable engines implement the same
  JSONL→json.Unmarshal→session.NewNormalizer().NormalizeRecord→gojq
  Run/Next→limit loop: internal/query/engine/stage2."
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
Two reachable engines implement the same JSONL→json.Unmarshal→session.NewNormalizer().NormalizeRecord→gojq Run/Next→limit loop: internal/query/engine/stage2.go:158-241/390-420 and internal/mcp/query/engine/query.go:239-398, with mcp/query/stage using one and mcp/query/discovery the other.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793467600719` · ts `2026-10-31T17:26:40.719Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ProcessFile`、`ProcessFileWithTimeRange`、`streamFilesWithJQ`、`readJSONLFile`、`LoadTurnsForSession`
- 涉及文件：
- `internal/query/engine/stage2.go:158`
- `internal/query/engine/stage2.go:390`
- `internal/mcp/query/engine/query.go:239`
- `internal/mcp/query/engine/query.go:307`
- kind：`duplication`
- verdict：`duplicate-implementation`

## Requested action
Collapse to one engine: keep scope/file discovery separate, put the record stream + jq runner in a single shared package, and delete the second loop.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-31T17:26:40.719Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-jsonl-gojq-engines`（routine `architecture-analysis`，runId `architecture-analysis-1793467600719`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/engine/stage2.go`
- `internal/mcp/query/engine/query.go`
- `tasks/gap-routine-architecture-analysis-dup-jsonl-gojq-engines.md`