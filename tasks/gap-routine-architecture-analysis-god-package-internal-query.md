---
id: gap-routine-architecture-analysis-god-package-internal-query
title: "architecture-analysis: internal/query still holds 12 non-test files /
  2155 lines / 17 structs / 38 functions mixing seven unrelated builder
  families, although 10 subpackages (catal"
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
internal/query still holds 12 non-test files / 2155 lines / 17 structs / 38 functions mixing seven unrelated builder families, although 10 subpackages (catalog, common, engine, files, resources, shell_helpers, stats, stream, templates, turnindex) already exist; archguard reports fanOut=9.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793554027239` · ts `2026-11-01T17:27:07.239Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildContextQuery`、`BuildFileAccessQuery`、`BuildProjectState`、`BuildSessionStats`、`BuildSuccessfulPrompts`、`ProjectErrorSignals`、`RunToolsQuery`、`RunUserMessagesQuery`
- 涉及文件：
- `internal/query/context.go:22`
- `internal/query/file_access.go:14`
- `internal/query/project_state.go:38`
- `internal/query/stats_helpers.go:13`
- `internal/query/prompts.go:44`
- `internal/query/signal_errors.go:60`
- `internal/query/tools.go:16`
- `internal/query/messages.go:12`
- kind：`god-package`
- verdict：`god-package`

## Requested action
Move each builder family (prompts/, context/, projectstate/, signals/, files/) into a subpackage and leave internal/query as re-exports; AC: internal/query has <=6 files and <=15 exported symbols, go test ./internal/query/... green.

## Disposition

Fixed by this task (commit `d54b127` on `task/gap-routine-architecture-analysis-god-package-internal-query`).

复核（动手前的基线读数，逐项对得上 finding）：`internal/query` 顶层 12 个非测试 `.go` 文件、42 个导出符号、38 个函数；`BuildContextQuery`/`BuildFileAccessQuery`/`BuildProjectState`/`BuildSessionStats`/`BuildSuccessfulPrompts`/`ProjectErrorSignals`/`RunToolsQuery`/`RunUserMessagesQuery` 八个观测符号都在顶层。

处置：按 builder family 拆到子包，顶层只留一个 re-export facade。

- `internal/query/context/` ← `BuildContextQuery` + `ContextQuery`/`ContextOccurrence`/`TurnPreview`/`ErrorDetail`
- `internal/query/files/` ← `BuildFileAccessQuery` + `FileAccessQuery`/`FileAccessEvent`，以及 `DetectFileChurn`/`FileChurnOptions`
- `internal/query/prompts/` ← `BuildSuccessfulPrompts` + prompt 结果类型
- `internal/query/projectstate/` ← `BuildProjectState` + `ProjectState`/`FileActivity`/`IncompleteTask`/`ProjectStateOptions`
- `internal/query/signals/` ← `ProjectErrorSignals` 及 error-signal 投影
- `internal/query/stats/` ← `BuildSessionStats`/`AnalyzeTimeSeries`（与既有 stdlib stats helpers 同包）
- `internal/query/reexport.go` ← 只保留调用方仍在用的名字（`ErrorSignalFields`/`ErrorSignalJoinJQ`/`ProjectErrorSignals` 等），`internal/mcp/executor` 的消费面不变

读数与验证（在 worktree 上实跑，不是引用）：

- L_G internal/query: files=1 non_test_files=1 exported_symbols=13, was files=12 exported_symbols=42；target <=6 / <=15
- `go test ./internal/query/...`：13 个包全部 ok（含新增的 context/projectstate/prompts/signals）
- `go build ./...` 与 `go vet ./...`：通过
- 依赖方 `go test ./internal/mcp/executor/... ./internal/mcp/pipeline/... ./internal/mcp/query/...`：通过（facade 的 `ErrorSignalJoinJQ`/`ProjectErrorSignals` 契约未变）
- `TestInternalQueryStaysThin` 把本次 AC 固化成机械棘轮（`internal/query` <=6 个 `.go` 文件、<=15 个导出符号）；负向控制已跑：把上限压到 1 个文件 / 12 个导出符号时该测试分别变红并打印实际读数，恢复后变绿
- 本任务未运行 architecture-analysis 探针（探针只立案），修复由派发链执行；下一次探针轮次将以同一指标复核是否复发

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-01T17:27:07.239Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-internal-query`（routine `architecture-analysis`，runId `architecture-analysis-1793554027239`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/context.go`
- `internal/query/context_test.go`
- `internal/query/file_access.go`
- `internal/query/file_access_test.go`
- `internal/query/file_churn.go`
- `internal/query/loader.go`
- `internal/query/messages.go`
- `internal/query/messages_test.go`
- `internal/query/options.go`
- `internal/query/project_state.go`
- `internal/query/project_state_test.go`
- `internal/query/prompts.go`
- `internal/query/prompts_test.go`
- `internal/query/signal_errors.go`
- `internal/query/signal_errors_test.go`
- `internal/query/stats_helpers.go`
- `internal/query/stats_helpers_test.go`
- `internal/query/tools.go`
- `internal/query/tools_test.go`
- `internal/query/types.go`
- `internal/query/context/context.go` (new)
- `internal/query/context/context_test.go` (new)
- `internal/query/files/file_access.go` (new)
- `internal/query/files/file_access_test.go` (new)
- `internal/query/files/file_churn.go` (new)
- `internal/query/projectstate/project_state.go` (new)
- `internal/query/projectstate/project_state_test.go` (new)
- `internal/query/prompts/prompts.go` (new)
- `internal/query/prompts/prompts_test.go` (new)
- `internal/query/reexport.go` (new)
- `internal/query/reexport_test.go` (new)
- `internal/query/signals/signal_errors.go` (new)
- `internal/query/signals/signal_errors_test.go` (new)
- `internal/query/stats/stats.go`
- `internal/query/stats/stats_helpers.go` (new)
- `internal/query/stats/stats_helpers_test.go` (new)
- `tasks/gap-routine-architecture-analysis-god-package-internal-query.md`