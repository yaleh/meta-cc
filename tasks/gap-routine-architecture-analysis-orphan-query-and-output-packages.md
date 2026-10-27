---
id: gap-routine-architecture-analysis-orphan-query-and-output-packages
title: "architecture-analysis: go list .Imports shows zero production importers
  for internal/output (1,105 non-test LOC, 8 files, fan-in 0),
  internal/query/pipeline (575 LOC, 5 files, fan-"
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
go list .Imports shows zero production importers for internal/output (1,105 non-test LOC, 8 files, fan-in 0), internal/query/pipeline (575 LOC, 5 files, fan-in 0) and internal/query/assistant (531 LOC, 1 file, fan-in 0); only each package's own in-package tests reference them, so 2,211 non-test LOC are still compiled and kept green every round with no caller.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793090292034` · ts `2026-10-27T08:38:12.034Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`GenerateSummary`、`ChunkToolCalls`、`Query`、`SelectResource`、`BuildAssistantMessages`、`BuildConversationTurns`
- 涉及文件：
- `internal/output/summary.go:19`
- `internal/output/chunker.go:127`
- `internal/query/pipeline/query.go:10`
- `internal/query/pipeline/resources.go:22`
- `internal/query/assistant/assistant.go:59`
- `internal/query/assistant/assistant.go:290`
- kind：`structural-drift`
- verdict：`confirmed`

## Requested action
Delete the three packages or wire their intended consumers; AC: `go list -deps ./... | grep -E 'internal/(output|query/pipeline|query/assistant)$'` is empty and `go build ./... && go test ./...` passes after removal.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-27T08:38:12.034Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `orphan-query-and-output-packages`（routine `architecture-analysis`，runId `architecture-analysis-1793090292034`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Resolution
- 复核成立：三个包在 `develop` 上零生产 importers（`grep -rn` 全仓非测试 Go 引用为空；`go list -deps ./...` 仅列出包自身，没有任何包依赖它们），只有各自包内 `_test.go` 引用 —— finding 描述属实。
- 处置：按 Requested action 的第一个选项**整包删除**（34 个文件，`git diff --numstat develop...HEAD` 全部为删除，7,484 行）。这是修掉，不是「已注意到」。
  - `internal/output`：CLI 输出格式化；Phase 26 移除 CLI 后遗留，`docs/core/phase-26-cli-removal-plan.md` Stage 26.3 已把它列为孤立包候选但当时未执行。
  - `internal/query/pipeline`、`internal/query/assistant`：其职责已分别由 MCP 侧 `internal/mcp/{pipeline,query,response}` 与 `internal/query` 的现役实现承担；两包自抽取后再无调用方。
- 判据实跑（worktree `gap-routine-architecture-analysis-orphan-query-and-output-packages`，commit 70e67e6）：
  - `go list -deps ./... | grep -E 'internal/(output|query/pipeline|query/assistant)$'` → 无输出（grep exit 1）
  - `go build ./...` → 通过（exit 0）
  - `go test ./...` → 全部包 `ok`，exit 0（含 `cmd/mcp-server`、`internal/mcp/*`、`tests`）
- 未改写历史记录：`docs/core/phase-26-cli-removal-plan.md`、`docs/plans/`、`_experiments/` 中的旧包名引用是历史快照，不在本次处置范围。
- L_D docLines=0 codeLines=7484 ratio=0.000 verdict=PASS axis=code:doc window=develop...HEAD

## Touches
- `internal/output/*.go`
- `internal/query/pipeline/*.go`
- `internal/query/assistant/*.go`
- `tasks/gap-routine-architecture-analysis-orphan-query-and-output-packages.md`