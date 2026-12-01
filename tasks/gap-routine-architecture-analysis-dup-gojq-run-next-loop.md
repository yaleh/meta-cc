---
id: gap-routine-architecture-analysis-dup-gojq-run-next-loop
title: "architecture-analysis: runJQQuery reimplements the gojq Run/Next/append
  loop that stream.Drain explicitly documents as 'the one place both engines'
  gojq Run/Next/limit loops live' "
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
runJQQuery reimplements the gojq Run/Next/append loop that stream.Drain explicitly documents as 'the one place both engines' gojq Run/Next/limit loops live' (stream.go:140); ApplyJQFilter is a live path via pipeline.applyJQPostFilter, so the two run loops can drift silently.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796084677071` · ts `2026-12-01T00:24:37.071Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`runJQQuery`、`parseJSONLRecords`、`ApplyJQFilter`、`Drain`、`Scan`
- 涉及文件：
- `internal/query/engine/jq.go:79`
- `internal/query/engine/jq.go:60`
- `internal/query/stream/stream.go:140`
- `internal/mcp/pipeline/pipeline.go:284`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Add an in-memory JSONL scanner to internal/query/stream and route ApplyJQFilter's collection through stream.Drain, deleting runJQQuery; AC: no gojq Run/Next loop exists outside stream (grep), and internal/query/engine + internal/mcp/pipeline jq tests pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-01T00:24:37.071Z

## Evidence
- 复核：finding 所述成立 —— `internal/query/engine/jq.go` 的 `runJQQuery` 用原生 `for { iter.Next() }` 重新实现 gojq 收集循环，与 `internal/query/stream/stream.go` 的 `Drain`（自述为两台引擎唯一的 Run/Next/limit 循环）重复；`ApplyJQFilter` 经 `internal/mcp/pipeline` 的 `applyJQPostFilter` 是活路径。
- 处置（已修掉）：新增 `stream.ReadJSONL` —— 纯内存 JSONL 扫描器（不开文件、不走 session normalizer，供已成形记录使用）；`ApplyJQFilter` 改为经 `stream.ReadJSONL` 解析、经 `stream.Drain` 收集；删除 `runJQQuery`。实现提交 574e579（`task/gap-routine-architecture-analysis-dup-gojq-run-next-loop`）。
- 实跑：`go build ./...`、`go vet ./internal/query/engine/... ./internal/query/stream/...`、`go test ./internal/query/engine/... ./internal/query/stream/... ./internal/mcp/pipeline/... ./internal/mcp/query/...` 全绿。
- 残留说明：`grep -rn '\.Next()' internal/` 在 stream 之外仍有 3 处 gojq 迭代器循环，均不在本 finding 的符号/文件表内，也不在 `## Touches` 声明内：`internal/query/engine/stage2.go` 的 `preflightTypeCheck`（类型错误分类探针，sibling `dup-jsonl-gojq-engines` 已登记为残余）、`internal/mcp/executor/providerquery/provider_query.go` 的 `RunJQ`、`internal/mcp/response/recommend/recipes.go` 的 `ValidateRecipes`。本 finding 的重复主体（jq.go 收集循环）已消除：`internal/query/engine/jq.go` 内 0 处 `iter.Next()`。
- L_D duplication: runjqquery_collector_sites_before=1 after=0 applyjqfilter_shared_drain=true stream_readjsonl_scanner_sites=1 jq_go_raw_next_sites=0 window=develop...HEAD（源码提交，不含 task_write 追加的任务记录文件）

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-gojq-run-next-loop`（routine `architecture-analysis`，runId `architecture-analysis-1796084677071`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/engine/jq.go`
- `internal/query/stream/stream.go`
- `internal/mcp/pipeline/pipeline.go`
- `tasks/gap-routine-architecture-analysis-dup-gojq-run-next-loop.md`
