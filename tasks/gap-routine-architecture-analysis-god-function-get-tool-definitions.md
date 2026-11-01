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
- [x] `.quay/routine-findings.jsonl` 中 finding `god-function-get-tool-definitions`（routine `architecture-analysis`，runId `architecture-analysis-1793554027239`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Resolution
复核结论：finding 属实 —— 原 `GetToolDefinitions` 位于 `internal/mcp/tools/tools.go:305-726`，共 422 行，17 个工具（15 个 `BuildTool`/`BuildAnalysisTool` + 2 个完整 `Tool` 字面量）全部内联。

处置：已修掉。按工具族拆成四个 schema builder 文件，`GetToolDefinitions` 只做拼接：
- `internal/mcp/tools/tooldefs_files.go` — cleanup_temp_files / get_session_directory / inspect_session_files / execute_stage2_query / get_session_metadata
- `internal/mcp/tools/tooldefs_analysis.go` — analyze_errors / analyze_bugs / quality_scan / get_work_patterns / get_timeline / get_tech_debt
- `internal/mcp/tools/tooldefs_query.go` — query_session_content / query_session_signals / query_file_activity / query_sessions
- `internal/mcp/tools/tooldefs_sequences.go` — query_edit_sequences / query_tool_sequences

验证（任务 worktree，提交 c54b529 上实跑）：
- `GetToolDefinitions` 现为 8 行（<=50）；新增 `TestGetToolDefinitionsStaysThin` 用 AST 钉住「<=50 行且仍返回 17 个工具」
- `go test ./internal/mcp/tools/ -run 'TestGetToolDefinitionsStaysThin|TestSchemaParamsAreWired|TestSchemaGateRejectsQueryOnlyParamOnAnalysisTool' -v` → 全 PASS
- `go test ./internal/mcp/... ./internal/release/... ./cmd/mcp-server/...` → 全绿
- `schema_param_wiring_test` 改为扫描 tools 包内全部非测试 `.go` 文件（原先只读 `tools.go`；schema 拆分后会提取到 0 个 `BuildTool` 调用，使 DIR-045 闸空转），并同步更新相关错误文案

- L_G GetToolDefinitions: lines_before=422 lines_after=8 tool_families=4 tools=17

## Touches
- `internal/mcp/tools/tools.go`
- `internal/mcp/tools/tooldefs_files.go` (new)
- `internal/mcp/tools/tooldefs_analysis.go` (new)
- `internal/mcp/tools/tooldefs_query.go` (new)
- `internal/mcp/tools/tooldefs_sequences.go` (new)
- `internal/mcp/tools/schema_param_wiring_test.go`
- `internal/mcp/tools/tools_test.go`
- `cmd/mcp-server/temp_file_manager_test.go`
- `cmd/mcp-server/integration_test.go`
- `internal/mcp/response/serialize/output_manager_test.go`
- `tasks/gap-routine-architecture-analysis-god-function-get-tool-definitions.md`

## Blocker

**2026-11-01T17:35:48.796Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=suite: 2026/11/02 01:35:42 ERROR tool execution failed tool_name=query_session_signals error="failed to get query files: failed to locate current session: no sessions found for project \"/data/home/yale/work/meta-cc-worktrees/gap-god-function-get-tool-definitions/cmd/mcp-server\" (hash: -data-home-yale-work-meta-cc-worktrees-gap-god-function-get-tool-definitions-cmd-mcp-server): checked transcript roots: claude=/tmp/TestQueryToolsDoNotUseCLI116331023/001/.claude/projects (project-hash), codex=/tmp/TestQueryToolsDoNotUseCLI116331023/002/codex-home/sessions" error_type=general_error
- run_id：wk-prod-anchor
- session_id：f3da90a5-ed0b-4fa3-a6db-c7814c303491
- 真因复核（2026-11-02）：上面点名的 query_session_signals 日志不是失败腿；per-file FAIL 是 `cmd/mcp-server` 的 `TestCleanupOldFiles`。/tmp 里固定名 fixture 与 `CleanupOldFiles(1)`（`internal/mcp/response/serialize` 同轮并发包）及并发 worktree 共享同一 glob，fixture 在建好与断言之间被删，故 removed=0 / freed=0。已在本分支用私有 TMPDIR 隔离三个用例修复；两个测试二进制并发 ×25 复跑全绿，无断言放宽。
