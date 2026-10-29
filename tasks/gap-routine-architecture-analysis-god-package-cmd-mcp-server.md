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

## Resolution
已修复（2026-10-30，worker 分支 `task/gap-routine-architecture-analysis-god-package-cmd-mcp-server`）：

- 新增 `internal/mcp/transport`：JSON-RPC 请求/响应封套、有界逐行读取循环、响应与 panic 错误写出（原 `server.go` 的写出层 + `main.go` 的 `serveRequests`/`dispatchRequest`）。
- 新增 `internal/mcp/dispatch`：`HandleRequest` 方法路由（initialize / tools/list / tools/call / unknown）、tracing/metrics/panic 守卫与 tools/call 输出封套，经 `ToolExecutor` 接口调用执行器。
- `cmd/mcp-server/main.go` 只保留装配（配置、日志、tracing、资源监控、信号、启动读循环）；`server.go` 删除。
- 输出适配器（response_adapter / output_mode / file_reference / temp_file_manager）此前已委托 `internal/mcp/response`，本次不变。
- 原 `server_test.go` / `main_test.go` / `handle_tools_call_test.go` 迁移到对应 internal 包。

复核证据（archguard，本 worktree 实测）：
- 变更前 `archguard_detect_god_packages` → `cmd/mcp-server` fileCount=13, functions=55, reasons=[tooManyFunctions]。
- 变更后同一命令 → `cmd/mcp-server` 不再出现在 godPackages 列表（函数数降至 minFunctions=50 阈值以下）。
- `go build ./...` 通过；`go test ./cmd/mcp-server/... ./internal/mcp/transport/... ./internal/mcp/dispatch/...` 通过。

该轴仍暗,理由:本任务为 Go 包结构重构，未接入 ADR-007 的 L_D/L_G 计量，处置结论以 archguard god-package 复测为准

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-cmd-mcp-server`（routine `architecture-analysis`，runId `architecture-analysis-1793294762773`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `cmd/mcp-server/main.go`
- `cmd/mcp-server/server.go`
- `cmd/mcp-server/main_test.go`
- `cmd/mcp-server/server_test.go`
- `cmd/mcp-server/handle_tools_call_test.go`
- `cmd/mcp-server/executor_test.go`
- `cmd/mcp-server/integration_test.go`
- `internal/mcp/transport/message.go`
- `internal/mcp/transport/writer.go`
- `internal/mcp/transport/serve.go`
- `internal/mcp/transport/serve_test.go`
- `internal/mcp/dispatch/dispatch.go`
- `internal/mcp/dispatch/dispatch_test.go`
- `internal/mcp/dispatch/handle_tools_call_test.go`
- `tasks/gap-routine-architecture-analysis-god-package-cmd-mcp-server.md`