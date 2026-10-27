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
- [ ] `.quay/routine-findings.jsonl` 中 finding `orphan-query-and-output-packages`（routine `architecture-analysis`，runId `architecture-analysis-1793090292034`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/output/summary.go`
- `internal/output/chunker.go`
- `internal/query/pipeline/query.go`
- `internal/query/pipeline/resources.go`
- `internal/query/assistant/assistant.go`
- `tasks/gap-routine-architecture-analysis-orphan-query-and-output-packages.md`