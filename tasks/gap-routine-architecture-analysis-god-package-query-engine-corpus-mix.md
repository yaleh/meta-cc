---
id: gap-routine-architecture-analysis-god-package-query-engine-corpus-mix
title: "architecture-analysis: internal/mcp/query/engine is a single 469-line
  source file holding 20 functions and three unrelated responsibilities:
  time-range parsing (29-47), the gojq co"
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
internal/mcp/query/engine is a single 469-line source file holding 20 functions and three unrelated responsibilities: time-range parsing (29-47), the gojq compile/cache/stream executor (76-310), and Claude corpus path/JSONL/session resolution (312-468: GetQueryFiles, SessionQueryFiles, GetQueryBaseDir, GetJSONLFiles, LoadTurnsForSession), the latter duplicating locator's file-discovery concern.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796430350056` · ts `2026-12-05T00:25:50.056Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ParseTimeRange`、`ExpressionCache`、`QueryExecutor`、`GetQueryFiles`、`SessionQueryFiles`、`GetQueryBaseDir`、`GetJSONLFiles`、`LoadTurnsForSession`
- 涉及文件：
- `internal/mcp/query/engine/query.go:29`
- `internal/mcp/query/engine/query.go:76`
- `internal/mcp/query/engine/query.go:122`
- `internal/mcp/query/engine/query.go:312`
- `internal/mcp/query/engine/query.go:443`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Move the five corpus-resolution functions into internal/locator or a new internal/query/corpus package and keep query.go to execution; AC: query.go is <=300 lines and defines none of GetQueryFiles/SessionQueryFiles/GetQueryBaseDir/GetJSONLFiles/LoadTurnsForSession, all callers compile unchanged, and `go test ./internal/mcp/query/... ./internal/locator/...` + `go build ./...` pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-05T00:25:50.056Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-query-engine-corpus-mix`（routine `architecture-analysis`，runId `architecture-analysis-1796430350056`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 验证记录

处置：把 `GetQueryFiles` / `SessionQueryFiles` / `GetQueryBaseDir` / `GetJSONLFiles` / `LoadTurnsForSession` 五个语料解析函数整体移入新包 `internal/query/corpus`（实现逐字搬迁，仅改包名与 import），`internal/mcp/query/engine/query.go` 只剩 gojq 编译/缓存/流式执行与时间范围解析。

- L_G query-engine-corpus-mix: query_go_lines=291 engine_pkg_fanOut=2 corpus_pkg_fanOut=2 max_non_test_file_lines=291 window=develop...HEAD
- L_G 读数说明：291 = 重构后 `query.go` 行数（重构前 469）；engine 包内部依赖 `querycommon`/`stream` 共 2 条（重构前含 `locator` 为 3 条）；新 corpus 包内部依赖 `locator`/`stream` 共 2 条。全部为 `wc -l` 与 import 去重实测。
- 定义面：`grep -nE 'func (GetQueryFiles|SessionQueryFiles|GetQueryBaseDir|GetJSONLFiles|LoadTurnsForSession)\(' internal/mcp/query/engine/query.go` 无输出（exit 1）。
- AC 命令：`go test ./internal/mcp/query/... ./internal/locator/...` 全绿；`go build ./...` exit 0。附加 `go test ./internal/mcp/filters/... ./internal/query/corpus/...` 亦全绿。
- 调用方编译：MCP 公共面 `internal/mcp/query/facade.go` 仍导出同名函数（改为指向 `corpus`），`cmd/mcp-server/*`、`internal/mcp/executor/providerquery`、`internal/mcp/pipeline` 等对外调用方源码零改动；仅 3 个直接 `import .../engine` 的内部实现文件（discovery、discovery/metadata、filters）改指向 `corpus` 包——属于本次拆分本身的内部重定向，不属于对外 ABI 变化。

## Touches
- `internal/mcp/query/engine/query.go`
- `internal/query/corpus/corpus.go` (new)
- `internal/query/corpus/corpus_test.go` (new)
- `internal/mcp/query/facade.go`
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/query/discovery/metadata/metadata.go`
- `internal/mcp/filters/filters.go`
- `tasks/gap-routine-architecture-analysis-god-package-query-engine-corpus-mix.md`