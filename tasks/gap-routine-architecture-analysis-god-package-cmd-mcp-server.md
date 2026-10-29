---
id: gap-routine-architecture-analysis-god-package-cmd-mcp-server
title: "architecture-analysis: archguard flags cmd/mcp-server: 13 non-test
  files, 55 functions (> minFunctions=50, reason=tooManyFunctions), fanOut=12,
  fanIn=0; server.go alone is 323 LOC "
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
archguard flags cmd/mcp-server: 13 non-test files, 55 functions (> minFunctions=50, reason=tooManyFunctions), fanOut=12, fanIn=0; server.go alone is 323 LOC and main.go 173 LOC. AC: transport/dispatch/output extracted and `go build ./...` passes.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793294762773` · ts `2026-10-29T17:26:02.773Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`main`、`handleToolsCall`、`handleInitialize`、`handleToolsList`
- 涉及文件：
- `cmd/mcp-server/server.go:150`
- `cmd/mcp-server/server.go:118`
- `cmd/mcp-server/server.go:137`
- `cmd/mcp-server/main.go:37`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Extract JSON-RPC transport, tool dispatch and output adapters into internal packages; leave main.go as wiring only.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-29T17:26:02.773Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-cmd-mcp-server`（routine `architecture-analysis`，runId `architecture-analysis-1793294762773`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `cmd/mcp-server/server.go`
- `cmd/mcp-server/main.go`
- `tasks/gap-routine-architecture-analysis-god-package-cmd-mcp-server.md`