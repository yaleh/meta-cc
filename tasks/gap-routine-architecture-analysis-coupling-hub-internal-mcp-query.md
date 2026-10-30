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

## Outcome
复核（2026-10-31）确认 finding 属实：拆分前 `internal/mcp/query` 的非测试代码为 1,481 行 / 2 个文件，内部包 fanOut=11（`internal/config`、`internal/conversation`、`internal/locator`、`internal/parser`、`internal/provider`、`internal/provider/rawfiles`、`internal/query/catalog`、`internal/query/common`、`internal/query/engine`、`internal/query/files`、`internal/session`），与 finding 读数逐字一致；同时它被 7+ 个包导入（bidirectional hub）。已按职责拆分，并保留薄 facade：

- `internal/mcp/query/engine`：gojq 表达式编译/流式处理/文件处理 + 查询语料文件枚举（655 行，fanOut=4）
- `internal/mcp/query/discovery`：Stage-1 数据整形（Claude 目录/元数据、Codex rollout 摘要、按 provider 分解、JSONL schema/查询模板）（632 行，fanOut=6）
- `internal/mcp/query/stage`：get_session_directory / inspect_session_files / execute_stage2_query / get_session_metadata 的 MCP 参数解析与响应整形（229 行，fanOut=4）
- `internal/mcp/query`（facade.go）：仅 re-export 旧公开面（类型别名/函数变量），自身无逻辑（86 行，fanOut=3）

测试留在 facade 包，经同一公开面驱动；唯一的包私有断言（commonDirectory）随实现移入 `query/discovery`。DIR-045 schema/handler 参数接线门原本只静态扫描 `internal/mcp/query` 顶层目录，handler 的 `args[...]` 读取移入 `query/stage` 后，把该子包（及 discovery/engine）加入扫描路径。

验证读数（全部在任务 worktree 实跑）：
- `go build ./...` 通过。
- `go vet ./internal/mcp/query/... ./internal/mcp/tools/...` 通过。
- `go test -short ./...` 全绿；定向 `go test -short ./internal/mcp/query/... ./internal/mcp/tools/... ./cmd/mcp-server/... ./internal/mcp/executor/... ./internal/mcp/pipeline/...` 全绿。

- L_G archguard: hub_fanOut_before=11 hub_non_test_loc_before=1481 packages_after_split=4 max_non_test_loc=655 max_fanOut=6

L_G 读数说明：拆前口径 = 包内非测试 .go 的内部 import 去重计数（与 finding 的 fanOut=11 逐字一致）；拆后同口径逐包复测：facade 86/3、engine 655/4、discovery 632/6、stage 229/4，均 <800 行且 fanOut<=6。archguard 重跑（noCache=true，projectRoot=任务 worktree）的包图同样报 engine fanOut=3、discovery fanOut=6；facade/stage 为纯 re-export/薄 handler，未在包图节点中单独出边。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `coupling-hub-internal-mcp-query`（routine `architecture-analysis`，runId `architecture-analysis-1793381183335`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/**`
- `internal/mcp/tools/schema_param_wiring_test.go`
- `tasks/gap-routine-architecture-analysis-coupling-hub-internal-mcp-query.md`
