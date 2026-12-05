---
id: gap-routine-architecture-analysis-dup-pipeline-stats-render-blocks
title: "architecture-analysis: In the 510-line single-file pipeline package the
  stats dispatch is duplicated at 341-348 vs 429-436 (0.82 normalized-token
  similarity) and the AdaptResponse/"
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
In the 510-line single-file pipeline package the stats dispatch is duplicated at 341-348 vs 429-436 (0.82 normalized-token similarity) and the AdaptResponse/TSV/Serialize render block at 439-465 vs 483-509 (0.87), and the copies have drifted: stats_first discards every GenerateStats error at 431/433/435 while stats_only propagates it at 349-355, and the adaptation error is wrapped at 490 but returned raw at 446.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796430350056` · ts `2026-12-05T00:25:50.056Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildStatsOnlyResponse`、`BuildStatsFirstResponse`、`BuildStandardResponse`、`generateStats`、`renderResponse`
- 涉及文件：
- `internal/mcp/pipeline/pipeline.go:341`
- `internal/mcp/pipeline/pipeline.go:429`
- `internal/mcp/pipeline/pipeline.go:439`
- `internal/mcp/pipeline/pipeline.go:483`
- `internal/mcp/pipeline/pipeline.go:490`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Extract generateStats(jsonlData,useTimestampStats,statsLevel)(string,error) and renderResponse(cfg,parsedData,args,toolName,paginationMeta,outputFormat)(string,error) and delegate from all three builders; AC: one stats dispatch and one render block remain, zero `stats, _ =` in pipeline.go, an injected GenerateStats failure returns an error on both stats_only and stats_first paths, and `go test ./internal/mcp/pipeline/...` + `go build ./...` pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-05T00:25:50.056Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-pipeline-stats-render-blocks`（routine `architecture-analysis`，runId `architecture-analysis-1796430350056`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/pipeline/pipeline.go`
- `tasks/gap-routine-architecture-analysis-dup-pipeline-stats-render-blocks.md`