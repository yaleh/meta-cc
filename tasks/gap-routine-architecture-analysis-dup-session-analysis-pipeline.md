---
id: gap-routine-architecture-analysis-dup-session-analysis-pipeline
title: "architecture-analysis: Go AST normalized-body scan: QualityScan
  (617-640) and GetWorkPatterns (648-671) are 24-line/23-statement Type-2 clones
  (loadData -> applyTimeWindow -> stats"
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
Go AST normalized-body scan: QualityScan (617-640) and GetWorkPatterns (648-671) are 24-line/23-statement Type-2 clones (loadData -> applyTimeWindow -> stats_only branch -> analyzer call -> Warnings -> marshalResult) differing only in analyzer function and label; ~24 lines savable.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793381183335` · ts `2026-10-30T17:26:23.335Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Service.QualityScan`、`Service.GetWorkPatterns`
- 涉及文件：
- `internal/analysis/service.go:617`
- `internal/analysis/service.go:648`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract runAggregate(analyzerFn, statsOnlyFn, label) and collapse both methods to delegation; AC: both bodies <=3 lines and go test ./internal/analysis/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-30T17:26:23.335Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-session-analysis-pipeline`（routine `architecture-analysis`，runId `architecture-analysis-1793381183335`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Execution record
- 复核：finding 属实 —— `QualityScan` 与 `GetWorkPatterns` 各含 24 行同形流水线（loadData → applyTimeWindow → stats_only 分支 → analyzer 调用 → Warnings → marshalResult），差异仅在分析器函数与错误标签。
- 处置：已在 `internal/analysis/service.go` 抽出泛型 `runAggregate`，两个方法体均收敛为 1 条 return 委派语句（body statements 1 ≤ 3），stats_only 仍绕过注入分析器、load warnings 仍写回结果。
- 验证：`go test ./internal/analysis/...` → `ok github.com/yaleh/meta-cc/internal/analysis 1.959s`；`go build ./...` → OK；`go vet ./internal/analysis/...` → OK（commit 58c9fb1）。
- L_D duplication: shared_runAggregate_sites=1 duplicate_pipeline_blocks_after=0 body_statements_per_method=1 codeAdded=43 codeDeleted=38 window=develop...HEAD（源码 internal/analysis/service.go，不含任务记录文件）

## Touches
- `internal/analysis/service.go`
- `tasks/gap-routine-architecture-analysis-dup-session-analysis-pipeline.md`