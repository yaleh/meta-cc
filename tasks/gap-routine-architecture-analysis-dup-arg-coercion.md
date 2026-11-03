---
id: gap-routine-architecture-analysis-dup-arg-coercion
title: "architecture-analysis: internal/analysis re-implements the MCP param
  coercion that the leaf internal/mcp/params already owns
  (stringArg/intArg/boolArg are semantic copies of GetStr"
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
internal/analysis re-implements the MCP param coercion that the leaf internal/mcp/params already owns (stringArg/intArg/boolArg are semantic copies of GetStringParam/GetIntParam/GetBoolParam used at 27 call sites) and intArg has already diverged by dropping the int case GetIntParam accepts.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793726857206` · ts `2026-11-03T17:27:37.206Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`stringArg`、`intArg`、`intArgDefault`、`boolArg`、`GetStringParam`、`GetIntParam`、`GetBoolParam`
- 涉及文件：
- `internal/analysis/service.go:81`
- `internal/analysis/service.go:88`
- `internal/mcp/params/params.go:12`
- `internal/mcp/params/params.go:28`
- `internal/mcp/params/params.go:20`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Delete the local coercers and call internal/mcp/params (or relocate coercion to a neutral leaf), keeping intArgDefault's absent-vs-zero semantics; AC: zero local coercion helpers in internal/analysis, a test covers int/float64/absent, go test ./internal/analysis/... ./internal/mcp/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-03T17:27:37.206Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-arg-coercion`（routine `architecture-analysis`，runId `architecture-analysis-1793726857206`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## Verification
- Deleted `stringArg` / `intArg` / `intArgDefault` / `boolArg` from `internal/analysis`; every former call site now calls `internal/mcp/params` directly. `grep -rn "func stringArg\|func intArg\|func boolArg" internal/analysis/` returns nothing.
- `intArgDefault`'s absent-vs-explicit-zero semantics are preserved by `params.GetIntParam(args, key, def)` (explicit JSON `0` → `0`; absent key → `def`), covered by `TestSharedParamCoercion` (int / float64 / absent / explicit zero).
- `go test ./internal/analysis/... ./internal/mcp/...` passes.

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## ADR-007 Dark Axis
该轴仍暗,理由:本任务只删除重复的参数强转实现并补齐单测,未采集 archguard L_D/L_G 数值读数。

## Touches
- `internal/analysis/service.go`
- `internal/analysis/timeline.go`
- `internal/analysis/techdebt.go`
- `internal/analysis/aggregates.go`
- `internal/analysis/bugs.go`
- `internal/analysis/loader.go`
- `internal/analysis/sequences.go`
- `internal/analysis/service_time_range_test.go`
- `internal/mcp/params/params.go`
- `tasks/gap-routine-architecture-analysis-dup-arg-coercion.md`