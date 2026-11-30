---
id: gap-routine-architecture-analysis-dup-executor-registry-name-helper
title: "architecture-analysis: Two byte-identical 10-line helpers in the same
  package build the union of specialToolRegistry and queryHandlerRegistry under
  different names."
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
Two byte-identical 10-line helpers in the same package build the union of specialToolRegistry and queryHandlerRegistry under different names.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795998266498` · ts `2026-11-30T00:24:26.498Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`dispatchableTools`、`registeredToolNames`
- 涉及文件：
- `internal/mcp/executor/argument_validation_test.go:83`
- `internal/mcp/executor/corpus_tolerance_test.go:278`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Keep one union helper and update the call sites; AC: exactly one definition remains and `go test ./internal/mcp/executor/...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-30T00:24:26.498Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-executor-registry-name-helper`（routine `architecture-analysis`，runId `architecture-analysis-1795998266498`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/argument_validation_test.go`
- `internal/mcp/executor/corpus_tolerance_test.go`
- `tasks/gap-routine-architecture-analysis-dup-executor-registry-name-helper.md`