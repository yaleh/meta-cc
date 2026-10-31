---
id: gap-routine-architecture-analysis-dup-jsonl-gojq-engines
title: "architecture-analysis: Two reachable engines implement the same
  JSONL→json.Unmarshal→session.NewNormalizer().NormalizeRecord→gojq
  Run/Next→limit loop: internal/query/engine/stage2."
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
Two reachable engines implement the same JSONL→json.Unmarshal→session.NewNormalizer().NormalizeRecord→gojq Run/Next→limit loop: internal/query/engine/stage2.go:158-241/390-420 and internal/mcp/query/engine/query.go:239-398, with mcp/query/stage using one and mcp/query/discovery the other.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793467600719` · ts `2026-10-31T17:26:40.719Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ProcessFile`、`ProcessFileWithTimeRange`、`streamFilesWithJQ`、`readJSONLFile`、`LoadTurnsForSession`
- 涉及文件：
- `internal/query/engine/stage2.go:158`
- `internal/query/engine/stage2.go:390`
- `internal/mcp/query/engine/query.go:239`
- `internal/mcp/query/engine/query.go:307`
- kind：`duplication`
- verdict：`duplicate-implementation`

## Requested action
Collapse to one engine: keep scope/file discovery separate, put the record stream + jq runner in a single shared package, and delete the second loop.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-31T17:26:40.719Z

## Evidence
- 复核：两个引擎各自持有 JSONL→`json.Unmarshal`→`session.NewNormalizer().NormalizeRecord`→gojq `Run/Next`→limit 循环 —— `internal/query/engine/stage2.go`（`readJSONLFile`/`readJSONLFileBounded`/`streamFilesWithJQ`）与 `internal/mcp/query/engine/query.go`（`processFile`/`LoadTurnsForSession`），finding 所述成立。
- 处置（已修掉）：新增共享包 `internal/query/stream` —— `Scan`/`ReadFile` 是唯一的记录流，`Drain` 是唯一的 gojq 结果迭代器；两个引擎均改为委托，scope/file discovery 仍留在各自引擎。实现提交 f56f2c1。
- 实跑：`go test ./internal/query/stream/... ./internal/query/engine/... ./internal/mcp/query/...` 与 `go test -short ./cmd/mcp-server/... ./internal/mcp/...` 全绿（含 codex 归一化、大图行、limit/truncated、时间范围、skip warning 等既有用例）。
- 残留说明：Stage 2 preflight 的 `iter.Next` 仍在 `stage2.go`，但它是唯一的类型错误分类循环，不是两引擎重复的 limit 循环；`jq.go` 的 `runJQQuery` 属于另一入口，不在本 finding 的观测符号表内。
- L_D duplication: jsonl_gojq_engines_after=1 shared_record_stream_sites=1 jq_runner_sites=1 codeAdded=60 codeDeleted=211 window=develop...HEAD（源码 `stage2.go` + `query.go` + 新包 `internal/query/stream`，不含任务记录文件）

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-jsonl-gojq-engines`（routine `architecture-analysis`，runId `architecture-analysis-1793467600719`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/engine/stage2.go`
- `internal/mcp/query/engine/query.go`
- `internal/query/stream/stream.go`
- `internal/query/stream/stream_test.go`
- `tasks/gap-routine-architecture-analysis-dup-jsonl-gojq-engines.md`