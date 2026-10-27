---
id: gap-routine-architecture-analysis-dup-tool-sequence-engine
title: "architecture-analysis: Two tool-sequence engines exist and neither is
  reachable from production: query/sequences (289 LOC, fan-in 0) has no
  importer, and analyzer/session/sequences"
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
Two tool-sequence engines exist and neither is reachable from production: query/sequences (289 LOC, fan-in 0) has no importer, and analyzer/session/sequences.go is reachable only via facade.DetectToolSequences, which no non-test caller invokes; the copies have diverged (query honors BuiltinTools and resolves per-turn timestamps, analyzer keeps File/Command and accumulates every timestamped entry for each occurrence).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793090292034` · ts `2026-10-27T08:38:12.034Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildToolSequenceQuery`、`DetectToolSequences`、`extractToolCallsWithTurns`、`findAllSequences`、`calculateSequenceTimeSpan`
- 涉及文件：
- `internal/query/sequences/sequences.go:49`
- `internal/analyzer/session/sequences.go:40`
- `internal/analyzer/session/sequences.go:59`
- `internal/analyzer/session/sequences.go:147`
- `internal/analyzer/facade.go:204`
- kind：`duplication`
- verdict：`divergent-implementation`

## Requested action
Keep exactly one engine (delete query/sequences, and either wire or delete facade.DetectToolSequences); AC: one sequence implementation is reachable from the MCP tool surface and a shared table test asserts identical pattern/occurrence/time-span output.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-27T08:38:12.034Z

## Resolution
- 复核：2026-10-27 在 `task/gap-routine-architecture-analysis-dup-tool-sequence-engine` 上复核 finding `dup-tool-sequence-engine`（routine `architecture-analysis`、runId `architecture-analysis-1793090292034`、verdict `divergent-implementation`）。`git grep -n 'internal/query/sequences' develop -- '*.go'` 只命中该包自己的测试文件（无生产 importer）；`git grep -n 'DetectToolSequences' develop -- '*.go'` 显示 `facade.DetectToolSequences` 只有定义、没有任何调用者。两副本确已分叉：query 侧尊重 `BuiltinTools` 并按 turn 解析时间戳，analyzer 侧保留 `File`/`Command` 却把会话内每个带时间戳的 entry 都计入每个 occurrence 的 time span。finding 成立。
- 处置：已修复，只保留一个引擎。
  - 删除 `internal/query/sequences`（`sequences.go` 289 行 + 两个测试文件，共 694 行）。
  - `internal/analyzer/session/sequences.go` 成为唯一实现，吸收 query 副本的两项能力：`IncludeBuiltin` 过滤与具体 pattern 匹配；time span 改为只取该 occurrence 自身首末工具的时间戳（旧实现遍历整个会话的带时间戳 entry，导致跨度虚高）。
  - 新增 `ToolSequenceOptions` 与 `DetectToolSequencesQuery`（阈值非法返回 `ErrInvalidInput`），经 `analyzer.DetectToolSequencesQuery` → `analysis.Service.QueryToolSequences` → `internal/mcp/executor` 注册为 MCP 工具 `query_tool_sequences`；无调用者的 `facade.DetectToolSequences` 包装已删除。
  - 共享表测试落在 `internal/analyzer/session/sequences_test.go` 的 `TestDetectToolSequencesQuery_CanonicalOutput`，断言 pattern、occurrence turn 区间与 time span 的完整输出（6 个场景：重复模式、ASCII `->` 模式、builtin 过滤、逐工具 file/command 明细、阈值以下为空、time span 只覆盖模式内工具）。
- 可核读数：
  - `grep -rn --include="*.go" 'internal/query/sequences' .` → 实现代码 0 命中（仅注释提及）；`grep -rn 'func DetectToolSequences' internal/analyzer/facade.go` → 0（只剩 `DetectToolSequencesQuery`）。
  - `go build ./...` → 通过；`go test ./internal/analyzer/... ./internal/analysis/... ./internal/mcp/... ./cmd/mcp-server/... ./internal/release/... ./internal/query/...` → 全部包 `ok`（exit 0）。
- L_D axis=code:doc codeAdded=627 codeDeleted=799 docAdded=24 docDeleted=20 ratio=0.038 window=develop...HEAD

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-tool-sequence-engine`（routine `architecture-analysis`，runId `architecture-analysis-1793090292034`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/sequences/sequences.go` (deleted)
- `internal/query/sequences/sequences_test.go` (deleted)
- `internal/query/sequences/sequences_internal_test.go` (deleted)
- `internal/analyzer/session/sequences.go`
- `internal/analyzer/session/sequences_test.go` (new)
- `internal/analyzer/session/workflow.go`
- `internal/analyzer/facade.go`
- `internal/analysis/service.go`
- `internal/mcp/executor/analysis_handlers.go`
- `internal/mcp/executor/corpus_tolerance_test.go`
- `internal/mcp/executor/edit_sequences_handler_test.go`
- `internal/mcp/tools/tools.go`
- `cmd/mcp-server/server_test.go`
- `cmd/mcp-server/tools_test.go`
- `cmd/mcp-server/tools_schema_test.go`
- `cmd/mcp-server/executor_phase25_cleanup_test.go`
- `cmd/mcp-server/executor_no_cli_test.go`
- `README.md`
- `CLAUDE.md`
- `docs/DOCUMENTATION_MAP.md`
- `docs/guides/integration.md`
- `docs/guides/mcp.md`
- `docs/reference/features.md`
- `docs/reference/corpus-tolerance-gate.md`
- `.claude-plugin/marketplace.json`
- `plugin-src/.claude-plugin/marketplace.json`
- `plugin-src/.claude-plugin/plugin.json`
- `tasks/gap-routine-architecture-analysis-dup-tool-sequence-engine.md`