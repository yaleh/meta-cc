---
id: gap-routine-architecture-analysis-coupling-hub-internal-mcp-query
title: "architecture-analysis: internal/mcp/query is a bidirectional hub:
  fanIn=7 AND fanOut=11, 1,481 non-test LOC in 2 files (query.go 655, stage.go
  826), 27 package-level functions (38 "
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
internal/mcp/query is a bidirectional hub: fanIn=7 AND fanOut=11, 1,481 non-test LOC in 2 files (query.go 655, stage.go 826), 27 package-level functions (38 incl. methods), mixing the gojq expression engine/file streaming with MCP session-directory/stage2 handler shaping.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793381183335` · ts `2026-10-30T17:26:23.335Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`NewQueryExecutor`、`QueryExecutor.RunQuery`、`GetQueryFiles`、`HandleGetSessionDirectory`、`HandleInspectSessionFiles`、`HandleExecuteStage2Query`、`HandleGetSessionMetadata`
- 涉及文件：
- `internal/mcp/query/query.go:132`
- `internal/mcp/query/query.go:399`
- `internal/mcp/query/query.go:440`
- `internal/mcp/query/stage.go:44`
- `internal/mcp/query/stage.go:327`
- `internal/mcp/query/stage.go:388`
- `internal/mcp/query/stage.go:491`
- kind：`coupling`
- verdict：`confirmed`

## Requested action
Split into internal/mcp/query/engine (compile/stream/process + file enumeration) and internal/mcp/query/stage (MCP handlers/schemas), keeping a thin facade; AC: each package <800 LOC and fanOut<=6.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-30T17:26:23.335Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `coupling-hub-internal-mcp-query`（routine `architecture-analysis`，runId `architecture-analysis-1793381183335`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/query.go`
- `internal/mcp/query/stage.go`
- `tasks/gap-routine-architecture-analysis-coupling-hub-internal-mcp-query.md`