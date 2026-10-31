---
id: gap-routine-architecture-analysis-dup-filters-file-loaders
title: "architecture-analysis: internal/mcp/filters re-implements GetJSONLFiles
  verbatim (same ReadDir/Ext/Info/modTime sort) and LoadTurnsForSession minus
  the session.Normalizer step, so "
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
internal/mcp/filters re-implements GetJSONLFiles verbatim (same ReadDir/Ext/Info/modTime sort) and LoadTurnsForSession minus the session.Normalizer step, so the two code paths return differently-normalized records.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793467600719` · ts `2026-10-31T17:26:40.719Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`getJSONLFiles`、`loadTurnsForSession`、`GetJSONLFiles`、`LoadTurnsForSession`
- 涉及文件：
- `internal/mcp/filters/filters.go:408`
- `internal/mcp/filters/filters.go:363`
- `internal/mcp/query/engine/query.go:561`
- `internal/mcp/query/engine/query.go:599`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Delete the private copies and call mcquery.GetJSONLFiles / LoadTurnsForSession (the engine package does not import filters, so no cycle); if raw records are needed add a normalize flag rather than forking the loader.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-31T17:26:40.719Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-filters-file-loaders`（routine `architecture-analysis`，runId `architecture-analysis-1793467600719`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Verification
- 复核：`internal/mcp/filters/filters.go` 确有私有 `getJSONLFiles`（`os.ReadDir`/扩展名/`entry.Info`/modTime 降序，与引擎逐字一致）与私有 `loadTurnsForSession`（用 `parser.ReadAllFiltered` 直读，**缺** `session.NewNormalizer()`），引擎侧 `GetJSONLFiles`/`LoadTurnsForSession` 为规范实现（当前 develop 行号 486/524，finding 记录为 561/599，因同类合并漂移）。
- 处置：删除私有 `getJSONLFiles` 与私有加载循环，`loadTurnsForSession` 改为一行委托 `engine.LoadTurnsForSession`，filters 与 query 共用同一套文件排序、image 剥离与 Codex 记录归一化；`engine` 不 import `filters`，无环。
- 实跑：`go build ./internal/mcp/filters/... ./internal/mcp/query/... ./cmd/mcp-server/...` exit 0；`go test -count=1 ./internal/mcp/filters/... ./internal/mcp/query/...` 全部 ok；`go test ./cmd/mcp-server/...` ok；`go vet ./internal/mcp/filters/...` exit 0。
- Diff：`internal/mcp/filters/filters.go | 7 insertions(+), 97 deletions(-)`，commit `7d37ca7`。

## Axis Record
- L_D: codeAdded=7 codeDeleted=97 docLines=0 ratio=0.000 window=develop...HEAD（源码 `internal/mcp/filters/filters.go`；不含 task_write 追加的任务记录文件）

## Touches
- `internal/mcp/filters/filters.go`
- `internal/mcp/query/engine/query.go`
- `tasks/gap-routine-architecture-analysis-dup-filters-file-loaders.md`