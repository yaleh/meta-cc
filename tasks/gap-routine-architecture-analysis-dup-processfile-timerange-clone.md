---
id: gap-routine-architecture-analysis-dup-processfile-timerange-clone
title: "architecture-analysis: ProcessFileWithTimeRange (307-398) is ProcessFile
  (239-306) plus a 16-line timestamp guard, and StreamFilesWithTimeRange
  (211-239) is StreamFiles (181-210) w"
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
ProcessFileWithTimeRange (307-398) is ProcessFile (239-306) plus a 16-line timestamp guard, and StreamFilesWithTimeRange (211-239) is StreamFiles (181-210) with one call renamed — ~96 of ~190 lines identical, confirmed by diff.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793467600719` · ts `2026-10-31T17:26:40.719Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ProcessFile`、`ProcessFileWithTimeRange`、`StreamFiles`、`StreamFilesWithTimeRange`
- 涉及文件：
- `internal/mcp/query/engine/query.go:181`
- `internal/mcp/query/engine/query.go:211`
- `internal/mcp/query/engine/query.go:239`
- `internal/mcp/query/engine/query.go:307`
- kind：`duplication`
- verdict：`exact-clone`

## Requested action
Replace the four methods with processFile(ctx,file,code,*ParsedTimeRange) and streamFiles(ctx,files,code,limit,*ParsedTimeRange); the no-time-range variants pass nil.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-31T17:26:40.719Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-processfile-timerange-clone`（routine `architecture-analysis`，runId `architecture-analysis-1793467600719`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Verification
- 复核：原 `query.go:181-385` 确为所述重复（`StreamFilesWithTimeRange` 与 `StreamFiles` 仅一次调用名不同；`ProcessFileWithTimeRange` 与 `ProcessFile` 相差一个 16 行时间戳守卫）。
- 处置：合并为未导出 `streamFiles(ctx, files, code, limit, *ParsedTimeRange)` / `processFile(ctx, filepath, code, *ParsedTimeRange)`，nil 表示不过滤；四个导出方法保留为一行委托，外部调用方不受影响。
- 实跑：`go build ./...` 通过；`go test -count=1 ./internal/mcp/query/... ./internal/mcp/executor/providerquery/... ./cmd/mcp-server/...` 全部 ok；`go vet ./internal/mcp/query/engine/ ./cmd/mcp-server/` 退出 0。
- Diff：`internal/mcp/query/engine/query.go | 16 insertions(+), 91 deletions(-)`，commit `3f373b4`。

## Axis Record
- 该轴仍暗,理由:本次为单文件内方法去重，工作区没有产出该轴数值读数的计量器

## Touches
- `internal/mcp/query/engine/query.go`
- `tasks/gap-routine-architecture-analysis-dup-processfile-timerange-clone.md`