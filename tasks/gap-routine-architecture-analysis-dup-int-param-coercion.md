---
id: gap-routine-architecture-analysis-dup-int-param-coercion
title: "architecture-analysis: Byte-identical 8-line map-key float64/int
  coercion is copied into internal/mcp/response because response cannot import
  executor/dispatch without a cycle (dis"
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
Byte-identical 8-line map-key float64/int coercion is copied into internal/mcp/response because response cannot import executor/dispatch without a cycle (dispatch -> internal/mcp/pipeline -> response), so the output-mode max_age_days path and the executor's limit handling can silently diverge.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793208343085` · ts `2026-10-28T17:25:43.085Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`getIntParam`、`GetIntParam`
- 涉及文件：
- `internal/mcp/response/output_manager.go:185`
- `internal/mcp/executor/dispatch/params.go:35`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move the Get*Param family into a leaf package (e.g. internal/mcp/params) imported by both packages and delete the local copy; AC: a single definition, go build ./... shows no new import path, tests green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-28T17:25:43.085Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-int-param-coercion`（routine `architecture-analysis`，runId `architecture-analysis-1793208343085`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/response/output_manager.go`
- `internal/mcp/executor/dispatch/params.go`
- `tasks/gap-routine-architecture-analysis-dup-int-param-coercion.md`