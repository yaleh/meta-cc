---
id: gap-routine-architecture-analysis-god-function-get-tool-definitions
title: "architecture-analysis: GetToolDefinitions spans lines 305-726 (422
  lines) and constructs 15 tool schemas inline via BuildTool/BuildAnalysisTool
  plus 2 full Tool literals, with per-"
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
GetToolDefinitions spans lines 305-726 (422 lines) and constructs 15 tool schemas inline via BuildTool/BuildAnalysisTool plus 2 full Tool literals, with per-tool property maps embedded in the body.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793554027239` · ts `2026-11-01T17:27:07.239Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`GetToolDefinitions`
- 涉及文件：
- `internal/mcp/tools/tools.go:305`
- kind：`god-function`
- verdict：`god-function`

## Requested action
Extract one schema builder per tool family into separate files and make GetToolDefinitions concatenate them; AC: GetToolDefinitions <=50 lines, 17 tools still returned, schema_param_wiring_test green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-01T17:27:07.239Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-function-get-tool-definitions`（routine `architecture-analysis`，runId `architecture-analysis-1793554027239`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/tools/tools.go`
- `tasks/gap-routine-architecture-analysis-god-function-get-tool-definitions.md`