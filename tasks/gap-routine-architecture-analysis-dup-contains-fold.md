---
id: gap-routine-architecture-analysis-dup-contains-fold
title: "architecture-analysis: Byte-identical 8-line case-insensitive
  slice-membership helper implemented twice under two names; the normalized-body
  scan matches exactly, and the 2026-11-0"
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
Byte-identical 8-line case-insensitive slice-membership helper implemented twice under two names; the normalized-body scan matches exactly, and the 2026-11-03 finding was rejected only by the rate cap so the copy still exists.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793813276394` · ts `2026-11-04T17:27:56.394Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`containsFold`、`containsFoldSlice`
- 涉及文件：
- `internal/conversation/filter.go:143`
- `internal/mcp/executor/querysessions/filter.go:89`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Export one helper (e.g. conversation.ContainsFold) and delete the copy; AC: exactly one non-test implementation remains and `go test ./internal/conversation/... ./internal/mcp/executor/...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-04T17:27:56.394Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-contains-fold`（routine `architecture-analysis`，runId `architecture-analysis-1793813276394`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 处置
复核 + 修掉（不是「已注意到」）：`.quay/routine-findings.jsonl:76` 确有该 finding（findingId `dup-contains-fold`，runId `architecture-analysis-1793813276394`，symbols `containsFold`/`containsFoldSlice`，verdict `confirmed`），且 develop 上两份实现逐字相同（仅函数名不同）。

- 修法：把 `internal/conversation/filter.go` 的私有 `containsFold` 导出为 `ContainsFold`（带说明注释，声明为唯一共享实现），`internal/mcp/executor/querysessions/filter.go` 改为调用 `conversation.ContainsFold` 并删除 `containsFoldSlice`。querysessions 已 import `conversation`，未新增依赖。
- 单一实现实核：`grep -rn 'func [A-Za-z]*[Cc]ontainsFold' internal --include=*.go` → 仅 `internal/conversation/filter.go:147 func ContainsFold`；`containsFoldSlice` 全仓零命中。
- 测试实核：`go test ./internal/conversation/... ./internal/mcp/executor/...` → ok（conversation / executor / sessiontools 全绿）；`go vet` 同两包无输出；`gofmt -l` 无输出。
- L_D duplication: duplicate_helper_impls_before=2 duplicate_helper_impls_after=1 shared_impl_sites=1 codeAdded=7 codeDeleted=12 window=develop...HEAD（源码 internal/conversation/filter.go + internal/mcp/executor/querysessions/filter.go，不含 task_write 追加的任务记录文件）

## Touches
- `internal/conversation/filter.go`
- `internal/mcp/executor/querysessions/filter.go`
- `tasks/gap-routine-architecture-analysis-dup-contains-fold.md`