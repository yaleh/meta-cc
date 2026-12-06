---
id: gap-routine-architecture-analysis-dup-file-path-extraction-local-copies
title: "architecture-analysis: Two package-local copies remain beside the
  documented single implementation: techdebt.getFilePath probes only
  file_path/path (0.939 similarity to ToolCall.Fi"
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
Two package-local copies remain beside the documented single implementation: techdebt.getFilePath probes only file_path/path (0.939 similarity to ToolCall.FilePath, drops notebook_path), and stats.extractFilePath returns "" as soon as file_path exists but is empty/non-string instead of falling through to path, so {'file_path':'','path':'/x'} is attributed inconsistently across analyzers.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796516777913` · ts `2026-12-06T00:26:17.913Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ToolCall.FilePath`、`getFilePath`、`extractFilePath`
- 涉及文件：
- `internal/types/toolcall.go:20`
- `internal/analyzer/techdebt/analyze.go:148`
- `internal/stats/files.go:78`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Delete both local helpers and call tc.FilePath(); AC: zero local extractors remain (grep), tests cover empty/non-string file_path falling through to path and notebook_path attribution, and go test ./internal/types/... ./internal/analyzer/techdebt/... ./internal/stats/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-06T00:26:17.913Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-file-path-extraction-local-copies`（routine `architecture-analysis`，runId `architecture-analysis-1796516777913`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/types/toolcall.go`
- `internal/analyzer/techdebt/analyze.go`
- `internal/stats/files.go`
- `tasks/gap-routine-architecture-analysis-dup-file-path-extraction-local-copies.md`