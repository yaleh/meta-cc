---
id: gap-routine-architecture-analysis-locator-god-package
title: "architecture-analysis: archguard godPackages flags internal/locator on
  highFanIn (15 distinct internal importers; 11 non-test files, 1399 non-test
  LOC, 7 structs/27 funcs) and the "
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
archguard godPackages flags internal/locator on highFanIn (15 distinct internal importers; 11 non-test files, 1399 non-test LOC, 7 structs/27 funcs) and the package mixes agy, codex and claude-session store layouts with generic path and subagent-transcript utilities.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796948877829` · ts `2026-12-11T00:27:57.829Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`AgyLocator`、`CodexLocator`、`SessionLocator`、`SubagentTranscripts`、`ResolveWorkingDir`
- 涉及文件：
- `internal/locator/agy.go:36`
- `internal/locator/codex.go:13`
- `internal/locator/env.go:24`
- `internal/locator/session_lookup.go:21`
- `internal/locator/transcript_paths.go:208`
- `internal/locator/workingdir.go:28`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Split into internal/locator/{session,transcript,agy,codex} leaf packages (or move provider locators under provider-owned leaves), keeping only shared path primitives at the root; AC: go list -deps ./... is acyclic, no locator package has more than 8 distinct internal importers, and go test ./internal/locator/... ./internal/provider/... ./internal/mcp/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-11T00:27:57.829Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `locator-god-package`（routine `architecture-analysis`，runId `architecture-analysis-1796948877829`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/locator/agy.go`
- `internal/locator/codex.go`
- `internal/locator/env.go`
- `internal/locator/session_lookup.go`
- `internal/locator/transcript_paths.go`
- `internal/locator/workingdir.go`
- `tasks/gap-routine-architecture-analysis-locator-god-package.md`