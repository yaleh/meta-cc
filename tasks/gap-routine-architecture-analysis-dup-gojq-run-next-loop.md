---
id: gap-routine-architecture-analysis-dup-gojq-run-next-loop
title: "architecture-analysis: runJQQuery reimplements the gojq Run/Next/append
  loop that stream.Drain explicitly documents as 'the one place both engines'
  gojq Run/Next/limit loops live' "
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
runJQQuery reimplements the gojq Run/Next/append loop that stream.Drain explicitly documents as 'the one place both engines' gojq Run/Next/limit loops live' (stream.go:140); ApplyJQFilter is a live path via pipeline.applyJQPostFilter, so the two run loops can drift silently.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796084677071` · ts `2026-12-01T00:24:37.071Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`runJQQuery`、`parseJSONLRecords`、`ApplyJQFilter`、`Drain`、`Scan`
- 涉及文件：
- `internal/query/engine/jq.go:79`
- `internal/query/engine/jq.go:60`
- `internal/query/stream/stream.go:140`
- `internal/mcp/pipeline/pipeline.go:284`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Add an in-memory JSONL scanner to internal/query/stream and route ApplyJQFilter's collection through stream.Drain, deleting runJQQuery; AC: no gojq Run/Next loop exists outside stream (grep), and internal/query/engine + internal/mcp/pipeline jq tests pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-01T00:24:37.071Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-gojq-run-next-loop`（routine `architecture-analysis`，runId `architecture-analysis-1796084677071`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/engine/jq.go`
- `internal/query/stream/stream.go`
- `internal/mcp/pipeline/pipeline.go`
- `tasks/gap-routine-architecture-analysis-dup-gojq-run-next-loop.md`