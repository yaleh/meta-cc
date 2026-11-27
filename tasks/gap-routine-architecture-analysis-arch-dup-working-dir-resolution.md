---
id: gap-routine-architecture-analysis-arch-dup-working-dir-resolution
title: "architecture-analysis: The workingDir->os.Getwd()->Abs fallback is
  copy-pasted 10+ times and has already drifted:
  providerquery/pipeline/claude/querysessions return the Getwd error"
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
The workingDir->os.Getwd()->Abs fallback is copy-pasted 10+ times and has already drifted: providerquery/pipeline/claude/querysessions return the Getwd error, while GetQueryFiles and analysis/loader silently substitute '.', so a cwd failure changes results per tool.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794418221808` · ts `2026-11-11T17:30:21.808Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ExecuteWithTimeRangeForProvider`、`ExecuteForSession`、`executeIndexedContent`、`GetQueryFiles`、`resolveProjectPath`、`GetQueryBaseDir`
- 涉及文件：
- `internal/mcp/executor/providerquery/provider_query.go:51`
- `internal/mcp/executor/providerquery/provider_query.go:113`
- `internal/mcp/executor/providerquery/provider_query.go:143`
- `internal/mcp/executor/providerquery/provider_query.go:174`
- `internal/mcp/query/engine/query.go:313`
- `internal/mcp/query/discovery/discovery.go:200`
- `internal/mcp/pipeline/pipeline.go:189`
- `internal/provider/claude/provider.go:97`
- `internal/mcp/executor/querysessions/sessions.go:87`
- `internal/analysis/loader.go:46`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Add locator.ResolveWorkingDir(workingDir string) (string, error) and replace every copy; AC: no os.Getwd() remains in non-test product code outside internal/locator and go test ./internal/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-11T17:30:21.808Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-dup-working-dir-resolution`（routine `architecture-analysis`，runId `architecture-analysis-1794418221808`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/providerquery/provider_query.go`
- `internal/mcp/query/engine/query.go`
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/pipeline/pipeline.go`
- `internal/provider/claude/provider.go`
- `internal/mcp/executor/querysessions/sessions.go`
- `internal/analysis/loader.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-working-dir-resolution.md`