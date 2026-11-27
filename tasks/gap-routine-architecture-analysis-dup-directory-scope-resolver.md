---
id: gap-routine-architecture-analysis-dup-directory-scope-resolver
title: "architecture-analysis: Two 31-line scope→Claude-session-directory
  resolvers are token-identical apart from the empty-result error text ('no
  sessions found for project' vs 'no sessi"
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
Two 31-line scope→Claude-session-directory resolvers are token-identical apart from the empty-result error text ('no sessions found for project' vs 'no sessions found for project: %s'), so one failure already reports two different messages; discovery.go:18 already imports engine, so no import-direction constraint justifies the copy.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794072555549` · ts `2026-11-07T17:29:15.549Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`GetDirectoryForScope`、`GetQueryBaseDir`
- 涉及文件：
- `internal/mcp/query/discovery/discovery.go:236`
- `internal/mcp/query/engine/query.go:400`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Make discovery.GetDirectoryForScope delegate to engine.GetQueryBaseDir (or move both to locator), pick one error message and delete the copy; AC: one resolver body remains and go test ./internal/mcp/query/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-07T17:29:15.549Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-directory-scope-resolver`（routine `architecture-analysis`，runId `architecture-analysis-1794072555549`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/query/engine/query.go`
- `tasks/gap-routine-architecture-analysis-dup-directory-scope-resolver.md`