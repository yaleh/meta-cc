---
id: gap-routine-architecture-analysis-god-object-analysis-service
title: "architecture-analysis: One 992-line file / single Service type owns 8
  unrelated analysis entry points plus provider and session loading; AnalyzeBugs
  spans 203 lines, loadProviderDa"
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
One 992-line file / single Service type owns 8 unrelated analysis entry points plus provider and session loading; AnalyzeBugs spans 203 lines, loadProviderData 181, loadData 104.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793554027239` · ts `2026-11-01T17:27:07.239Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Service`、`loadData`、`loadProviderData`、`AnalyzeBugs`、`AnalyzeErrors`、`GetTimeline`、`GetTechDebt`、`QueryToolSequences`
- 涉及文件：
- `internal/analysis/service.go:52`
- `internal/analysis/service.go:98`
- `internal/analysis/service.go:202`
- `internal/analysis/service.go:383`
- `internal/analysis/service.go:586`
- `internal/analysis/service.go:687`
- `internal/analysis/service.go:840`
- kind：`god-object`
- verdict：`god-object`

## Requested action
Extract provider/session loading into a loader type and one handler file per analysis family; AC: service.go <=300 lines, no method >100 lines, go test ./internal/analysis/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-01T17:27:07.239Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-object-analysis-service`（routine `architecture-analysis`，runId `architecture-analysis-1793554027239`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Execution record
- 复核：finding 属实 —— `internal/analysis/service.go` 拆前 992 行，单个 `Service` 同时承载会话加载（`loadData` 98 行、`loadProviderData` 39 行、`entriesFromRecords`）与 8 个互不相关的分析入口；bugs 一族（`AnalyzeBugs`/`shapeBugAnalysis`/`collectBugExamples`/`toolCallSessions`，383–580）约 198 行连续块（finding 记 203）。
- 处置：新增无状态 `sessionLoader` 类型（`loader.go`）独占 provider/session 加载：请求解析（scope/working_dir/provider/session_id 默认值）、会话文件定位（`FromSessionIDScoped` 边界保留）、claude JSONL 解析与 provider 归一化、warnings 汇总。按分析族拆出 `bugs.go`、`aggregates.go`、`timeline.go`、`techdebt.go`、`sequences.go`；`service.go` 只留门面（`Analyzers`/`Service`/构造器、参数助手、`marshalResult`、`AnalysisService`）。所有搬移的函数体逐字复制，行为不变。
- 验证：`go test -count=1 ./internal/analysis/...` → ok（连跑 3 次，1.9–2.6s）；`go test -count=1 ./cmd/mcp-server/... ./internal/mcp/executor/...` → ok（连跑 3 次）；`go build ./...`、`go vet ./internal/analysis/...` → OK。`wc -l internal/analysis/service.go` = 134（≤300）；AST 量测最长生产函数 59 行（≤100，拆前 98 行为 `loadData`）。`service_size_test.go` 把两条预算钉成机械棘轮（service.go ≤300 行、任何生产函数 ≤100 行）。
- L_D: service_lines_before=992 service_lines_after=134 max_method_lines_before=98 max_method_lines_after=59 family_files_after=5 window=develop...HEAD（源码提交，不含 task_write 追加的任务记录文件）

## Touches
- `internal/analysis/service.go`
- `internal/analysis/loader.go` (new)
- `internal/analysis/bugs.go` (new)
- `internal/analysis/aggregates.go` (new)
- `internal/analysis/timeline.go` (new)
- `internal/analysis/techdebt.go` (new)
- `internal/analysis/sequences.go` (new)
- `internal/analysis/service_size_test.go` (new)
- `tasks/gap-routine-architecture-analysis-god-object-analysis-service.md`
