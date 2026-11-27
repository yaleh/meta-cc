---
id: gap-routine-architecture-analysis-arch-god-file-query-discovery
title: "architecture-analysis: discovery.go is the package's only file - 632
  lines (513 non-comment) and 17 funcs - mixing provider dispatch, per-provider
  directory shaping, per-provider m"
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
discovery.go is the package's only file - 632 lines (513 non-comment) and 17 funcs - mixing provider dispatch, per-provider directory shaping, per-provider metadata shaping, JSONL schema/template data and filesystem helpers.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794245388971` · ts `2026-11-09T17:29:48.971Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildDirectoryResult`、`BuildMetadataResult`、`CollectDirectoryMetadata`、`claudeJSONLSchema`、`codexJSONLSchema`、`CountLines`
- 涉及文件：
- `internal/mcp/query/discovery/discovery.go:38`
- `internal/mcp/query/discovery/discovery.go:159`
- `internal/mcp/query/discovery/discovery.go:311`
- `internal/mcp/query/discovery/discovery.go:453`
- `internal/mcp/query/discovery/discovery.go:483`
- `internal/mcp/query/discovery/discovery.go:545`
- `internal/mcp/query/discovery/discovery.go:610`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into directory_result.go, metadata_result.go, schema_docs.go and file_meta.go; AC: no file exceeds 300 non-comment lines and package tests stay green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-09T17:29:48.971Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-query-discovery`（routine `architecture-analysis`，runId `architecture-analysis-1794245388971`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/discovery/discovery.go`
- `tasks/gap-routine-architecture-analysis-arch-god-file-query-discovery.md`