---
id: gap-routine-architecture-analysis-dup-provider-param-resolver
title: "architecture-analysis: Byte-identical omitted-provider resolver (31
  normalized tokens, 6 statements) implemented twice, and both doc comments
  claim to be the DIR-073 single source "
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
Byte-identical omitted-provider resolver (31 normalized tokens, 6 statements) implemented twice, and both doc comments claim to be the DIR-073 single source of truth.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794072555549` · ts `2026-11-07T17:29:15.549Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ProviderParam`、`stageProviderArg`
- 涉及文件：
- `internal/mcp/executor/dispatch/params.go:14`
- `internal/mcp/query/stage/stage.go:24`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Put one resolver in internal/config (both packages already import it) and delegate both call sites; AC: one implementation remains and go test ./internal/mcp/... ./internal/config/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-07T17:29:15.549Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-provider-param-resolver`（routine `architecture-analysis`，runId `architecture-analysis-1794072555549`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/dispatch/params.go`
- `internal/mcp/query/stage/stage.go`
- `tasks/gap-routine-architecture-analysis-dup-provider-param-resolver.md`