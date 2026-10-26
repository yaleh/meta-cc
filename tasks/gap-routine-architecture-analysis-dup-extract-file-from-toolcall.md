---
id: gap-routine-architecture-analysis-dup-extract-file-from-toolcall
title: "architecture-analysis: The identical 13-line helper probing
  file_path/notebook_path/path with the same string assertion is implemented
  twice in different top-level packages (analyz"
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
The identical 13-line helper probing file_path/notebook_path/path with the same string assertion is implemented twice in different top-level packages (analyzer and query), so tool-call-to-file attribution can drift between analysis and query paths.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793003869299` · ts `2026-10-26T08:37:49.299Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`extractFileFromToolCall`
- 涉及文件：
- `internal/analyzer/sequences.go:132`
- `internal/query/file_access.go:79`
- `internal/analyzer/churn.go:28`
- `internal/query/file_access.go:31`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Add ToolCall.FilePath() in internal/types and delete both package-local copies; AC: exactly one implementation of the helper remains and go test ./internal/analyzer/... ./internal/query/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-26T08:37:49.299Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-extract-file-from-toolcall`（routine `architecture-analysis`，runId `architecture-analysis-1793003869299`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/sequences.go`
- `internal/query/file_access.go`
- `internal/analyzer/churn.go`
- `tasks/gap-routine-architecture-analysis-dup-extract-file-from-toolcall.md`