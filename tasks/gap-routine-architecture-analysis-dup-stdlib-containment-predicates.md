---
id: gap-routine-architecture-analysis-dup-stdlib-containment-predicates
title: "architecture-analysis: Seven byte-identical hand-rolled membership
  predicates: five slice-membership loops (contains/containsString) and two
  substring loops (stringContains/contain"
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
Seven byte-identical hand-rolled membership predicates: five slice-membership loops (contains/containsString) and two substring loops (stringContains/containsSubstring) reimplement Go 1.24 stdlib slices.Contains and strings.Contains; prior finding dup-fold-membership-helpers named these but no task was filed.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795911847447` · ts `2026-11-29T00:24:07.447Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`contains`、`containsString`、`stringContains`、`containsSubstring`
- 涉及文件：
- `internal/config/config.go:225`
- `internal/analyzer/session/patterns_test.go:263`
- `internal/analyzer/editseq/testutil_test.go:4`
- `internal/analyzer/provenance_enforcement_test.go:536`
- `internal/analyzer/techdebt/testutil_test.go:34`
- `cmd/mcp-server/query_executor_test.go:719`
- `internal/parser/toolcall_json_test.go:112`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Replace every call site with slices.Contains / strings.Contains and delete the helpers; AC: zero func contains*(slice []string...) / stringContains / containsSubstring definitions remain and go test ./... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-29T00:24:07.447Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-stdlib-containment-predicates`（routine `architecture-analysis`，runId `architecture-analysis-1795911847447`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## ADR-007 dark-axis record
该轴仍暗,理由:本任务是删除重复的成员判定谓词并改用 Go 1.24 stdlib（slices.Contains/strings.Contains），不涉及层图/依赖边，无可测的 L_D/L_G 读数变化。

## Touches
- `internal/config/config.go`
- `internal/analyzer/session/patterns_test.go`
- `internal/analyzer/editseq/testutil_test.go`
- `internal/analyzer/editseq/edit_sequences_test.go`
- `internal/analyzer/provenance_enforcement_test.go`
- `internal/analyzer/techdebt/testutil_test.go`
- `internal/analyzer/techdebt/stats_test.go`
- `cmd/mcp-server/query_executor_test.go`
- `internal/parser/toolcall_json_test.go`
- `tasks/gap-routine-architecture-analysis-dup-stdlib-containment-predicates.md`