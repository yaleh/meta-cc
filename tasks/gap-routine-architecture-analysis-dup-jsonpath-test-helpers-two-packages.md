---
id: gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages
title: "architecture-analysis: Normalized-AST hash is identical for both helpers
  in two test packages: 21-line assertEstimatedJSONPathsExist + 35-line
  serializedPathExists (56 lines mainta"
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
Normalized-AST hash is identical for both helpers in two test packages: 21-line assertEstimatedJSONPathsExist + 35-line serializedPathExists (56 lines maintained twice), so an ADR-007 estimated_fields path-walker fix must land in both copies or they silently drift.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796171107276` · ts `2026-12-02T00:25:07.276Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`assertEstimatedJSONPathsExist`、`serializedPathExists`
- 涉及文件：
- `internal/analyzer/provenance_enforcement_test.go:357`
- `internal/analyzer/provenance_enforcement_test.go:379`
- `internal/analyzer/techdebt/testutil_test.go:21`
- `internal/analyzer/techdebt/testutil_test.go:43`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract both helpers into a shared internal/testutil package and have provenance_enforcement_test.go and techdebt/testutil_test.go call it; AC: grep finds exactly one definition of each symbol and go test ./internal/analyzer/... is green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-02T00:25:07.276Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-jsonpath-test-helpers-two-packages`（routine `architecture-analysis`，runId `architecture-analysis-1796171107276`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/provenance_enforcement_test.go`
- `internal/analyzer/techdebt/testutil_test.go`
- `tasks/gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages.md`