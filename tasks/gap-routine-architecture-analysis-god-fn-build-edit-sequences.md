---
id: gap-routine-architecture-analysis-god-fn-build-edit-sequences
title: "architecture-analysis: BuildEditSequences is a 280-line function in a
  495-line file that inlines file-set construction, uuid->session indexing,
  tool-call extraction, per-file event"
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
BuildEditSequences is a 280-line function in a 495-line file that inlines file-set construction, uuid->session indexing, tool-call extraction, per-file event grouping and sequence/stat building, so no phase can be exercised independently.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793726857206` · ts `2026-11-03T17:27:37.206Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildEditSequences`
- 涉及文件：
- `internal/analyzer/editseq/edit_sequences.go:173`
- kind：`god-function`
- verdict：`confirmed`

## Requested action
Extract the setup, grouping and aggregation phases into private helpers and add a table test per phase; AC: BuildEditSequences <=80 lines, go test ./internal/analyzer/editseq/... passes unchanged.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-03T17:27:37.206Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-fn-build-edit-sequences`（routine `architecture-analysis`，runId `architecture-analysis-1793726857206`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
- 复核：finding 记录于 `.quay/routine-findings.jsonl`（`findingId=god-fn-build-edit-sequences`，`verdict=confirmed`）。`BuildEditSequences` 原为 `internal/analyzer/editseq/edit_sequences.go:173` 起的 280 行函数，确实内联 file-set 构造、uuid→session 索引、tool-call 提取、per-file 事件分组、sequence/stat 聚合五个阶段。
- 处置：按阶段拆为 14 个私有 helper（`buildFileSet`、`indexSessionIDs`、`groupFileEvents`、`newEditSequencesResult`、`resolveQueriedPaths`、`buildFileSequence`、`readEditRatio`、`buildDocAggregates`、`applyCoAccess`、`collectFileSessions`、`computeCoAccessedDocs`、`resolveDocRole`、`computeDocVoid`、`computeSpecPrecisionGap`）；`BuildEditSequences` 现为 24 行（≤80）。
- 验证：`go test ./internal/analyzer/editseq/...` 既有测试文件未改动即通过（行为不变）；新增 `edit_sequences_phase_test.go` 的 7 个表驱动测试分别覆盖 setup / grouping / aggregation / signal 各阶段。
- 全仓构建：`go build ./...` 与 `go test ./internal/analyzer/...` 通过。

## Touches
- `internal/analyzer/editseq/edit_sequences.go`
- `internal/analyzer/editseq/edit_sequences_phase_test.go`
- `tasks/gap-routine-architecture-analysis-god-fn-build-edit-sequences.md`

## ADR-007 record
- L_G archguard: BuildEditSequences_lines_before=280 BuildEditSequences_lines_after=24 limit_lines=80 helpers_extracted=14 table_tests=7 window=develop...HEAD
