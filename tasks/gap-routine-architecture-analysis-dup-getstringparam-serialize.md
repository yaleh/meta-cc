---
id: gap-routine-architecture-analysis-dup-getstringparam-serialize
title: "architecture-analysis: Byte-identical 6-statement copy of
  params.GetStringParam inside a package that already imports internal/params
  (output_manager.go:13), while params.go:1-12 d"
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
Byte-identical 6-statement copy of params.GetStringParam inside a package that already imports internal/params (output_manager.go:13), while params.go:1-12 declares itself the single home precisely to prevent such copies.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794072555549` · ts `2026-11-07T17:29:15.549Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`getStringParam`、`GetStringParam`
- 涉及文件：
- `internal/mcp/response/serialize/adapter.go:130`
- `internal/params/params.go:18`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Delete the private helper and call paramspkg.GetStringParam; AC: no local getStringParam remains and go test ./internal/mcp/response/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-07T17:29:15.549Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-getstringparam-serialize`（routine `architecture-analysis`，runId `architecture-analysis-1794072555549`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/response/serialize/adapter.go`
- `internal/params/params.go`
- `tasks/gap-routine-architecture-analysis-dup-getstringparam-serialize.md`