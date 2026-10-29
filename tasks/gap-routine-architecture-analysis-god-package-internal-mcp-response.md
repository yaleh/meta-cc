---
id: gap-routine-architecture-analysis-god-package-internal-mcp-response
title: "architecture-analysis: archguard Go Atlas flags internal/mcp/response:
  10 non-test files, 57 functions (> minFunctions=50, reason=tooManyFunctions),
  9 structs; package mixes shape "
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
archguard Go Atlas flags internal/mcp/response: 10 non-test files, 57 functions (> minFunctions=50, reason=tooManyFunctions), 9 structs; package mixes shape inference (shape.go 371 LOC), serialization (adapter/tsv/output_manager) and recipes (222 LOC). AC: split yields >1 package and `go build ./...` + scoped tests still pass.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793294762773` · ts `2026-10-29T17:26:02.773Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`SerializeResponseTSV`、`DeriveResultShape`、`GenerateRecipes`、`ProjectRecords`、`BuildFileRefResponse`、`BuildEvidenceBundle`、`SelectOutputMode`、`AdaptResponse`
- 涉及文件：
- `internal/mcp/response/shape.go:1`
- `internal/mcp/response/adapter.go:1`
- `internal/mcp/response/output_manager.go:1`
- `internal/mcp/response/recipes.go:1`
- `internal/mcp/response/tsv.go:1`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Split into response/shape (DeriveResultShape+sample), response/serialize (tsv/adapter/output_manager) and response/recommend (recipes); keep a thin facade.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-29T17:26:02.773Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-internal-mcp-response`（routine `architecture-analysis`，runId `architecture-analysis-1793294762773`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/response/shape.go`
- `internal/mcp/response/adapter.go`
- `internal/mcp/response/output_manager.go`
- `internal/mcp/response/recipes.go`
- `internal/mcp/response/tsv.go`
- `tasks/gap-routine-architecture-analysis-god-package-internal-mcp-response.md`