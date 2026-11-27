---
id: gap-routine-architecture-analysis-arch-god-package-codex-backends
title: "architecture-analysis: internal/provider/codex is 1,190 non-test LOC in
  8 files with 70 funcs and 21 imports (6 internal), owning three backends
  (app-server RPC, modernc SQLite sta"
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
internal/provider/codex is 1,190 non-test LOC in 8 files with 70 funcs and 21 imports (6 internal), owning three backends (app-server RPC, modernc SQLite state DB, rollout parsing) plus dispatch/circuit breaking, still above the prior finding's 1,000-LOC/10-import ceiling even after rollout was split out.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794245388971` · ts `2026-11-09T17:29:48.971Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Provider`、`appServerBackend`、`listSessionsFromDB`、`scanSession`、`dispatch`
- 涉及文件：
- `internal/provider/codex/provider.go:42`
- `internal/provider/codex/appserver_provider.go:145`
- `internal/provider/codex/sqlite.go:17`
- `internal/provider/codex/sqlite.go:164`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Move the SQLite backend to internal/provider/codex/store and app-server glue into codex/appserver, leaving provider.go as facade; AC: package <=1,000 non-test LOC and <=10 imports, go test ./internal/provider/codex/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-09T17:29:48.971Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-god-package-codex-backends`（routine `architecture-analysis`，runId `architecture-analysis-1794245388971`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/provider.go`
- `internal/provider/codex/appserver_provider.go`
- `internal/provider/codex/sqlite.go`
- `tasks/gap-routine-architecture-analysis-arch-god-package-codex-backends.md`