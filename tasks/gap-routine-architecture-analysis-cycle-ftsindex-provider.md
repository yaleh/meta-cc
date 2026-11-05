---
id: gap-routine-architecture-analysis-cycle-ftsindex-provider
title: "architecture-analysis: Subsystem SCC internal/ftsindex <->
  internal/provider: ftsindex imports provider/projection only for SearchStrings
  (itembody.go:71) while provider/records Bu"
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
Subsystem SCC internal/ftsindex <-> internal/provider: ftsindex imports provider/projection only for SearchStrings (itembody.go:71) while provider/records BuildIndexedContent imports ftsindex (indexed_content.go:17); verified in the current tree, `go list -deps ./internal/ftsindex` contains internal/provider/projection and `go list -deps ./internal/provider/...` contains internal/ftsindex (1 each).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793899680741` · ts `2026-11-05T17:28:00.741Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`SearchStrings`、`BuildIndexedContent`、`rawSearchableText`
- 涉及文件：
- `internal/ftsindex/itembody.go:8`
- `internal/ftsindex/itembody.go:71`
- `internal/provider/records/indexed_content.go:8`
- `internal/provider/records/indexed_content.go:17`
- kind：`cycle`
- verdict：`confirmed`

## Requested action
Move SearchStrings (with Contents/Tostring/toolInput) into the leaf internal/conversation and have ftsindex call it there; AC: `go list -deps ./internal/ftsindex | grep internal/provider` is empty and `go test ./internal/ftsindex/... ./internal/provider/...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-05T17:28:00.741Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `cycle-ftsindex-provider`（routine `architecture-analysis`，runId `architecture-analysis-1793899680741`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/ftsindex/itembody.go`
- `internal/provider/records/indexed_content.go`
- `tasks/gap-routine-architecture-analysis-cycle-ftsindex-provider.md`