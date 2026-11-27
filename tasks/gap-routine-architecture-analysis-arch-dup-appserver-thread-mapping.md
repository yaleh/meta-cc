---
id: gap-routine-architecture-analysis-arch-dup-appserver-thread-mapping
title: "architecture-analysis: Both listing paths repeat the same 9-line
  appserver.MapThread -> Archived/Status(archived|active) mapping (296-304 vs
  400-408), so a change to archived-statu"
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
Both listing paths repeat the same 9-line appserver.MapThread -> Archived/Status(archived|active) mapping (296-304 vs 400-408), so a change to archived-status semantics must be applied on two independently drifting paths.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794418221808` · ts `2026-11-11T17:30:21.808Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`listSessionsFiltered`、`listSessionsPage`、`MapThread`
- 涉及文件：
- `internal/provider/codex/appserver_provider.go:296`
- `internal/provider/codex/appserver_provider.go:400`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract mapThreads(threads []appserver.Thread, archived bool) []conversation.Session and call it from both sites; AC: one MapThread loop remains and go test ./internal/provider/codex/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-11T17:30:21.808Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-dup-appserver-thread-mapping`（routine `architecture-analysis`，runId `architecture-analysis-1794418221808`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/appserver_provider.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-appserver-thread-mapping.md`