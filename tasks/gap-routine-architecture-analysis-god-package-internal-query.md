---
id: gap-routine-architecture-analysis-god-package-internal-query
title: "architecture-analysis: internal/query still holds 12 non-test files /
  2155 lines / 17 structs / 38 functions mixing seven unrelated builder
  families, although 10 subpackages (catal"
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
internal/query still holds 12 non-test files / 2155 lines / 17 structs / 38 functions mixing seven unrelated builder families, although 10 subpackages (catalog, common, engine, files, resources, shell_helpers, stats, stream, templates, turnindex) already exist; archguard reports fanOut=9.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793554027239` · ts `2026-11-01T17:27:07.239Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildContextQuery`、`BuildFileAccessQuery`、`BuildProjectState`、`BuildSessionStats`、`BuildSuccessfulPrompts`、`ProjectErrorSignals`、`RunToolsQuery`、`RunUserMessagesQuery`
- 涉及文件：
- `internal/query/context.go:22`
- `internal/query/file_access.go:14`
- `internal/query/project_state.go:38`
- `internal/query/stats_helpers.go:13`
- `internal/query/prompts.go:44`
- `internal/query/signal_errors.go:60`
- `internal/query/tools.go:16`
- `internal/query/messages.go:12`
- kind：`god-package`
- verdict：`god-package`

## Requested action
Move each builder family (prompts/, context/, projectstate/, signals/, files/) into a subpackage and leave internal/query as re-exports; AC: internal/query has <=6 files and <=15 exported symbols, go test ./internal/query/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-01T17:27:07.239Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-internal-query`（routine `architecture-analysis`，runId `architecture-analysis-1793554027239`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/context.go`
- `internal/query/file_access.go`
- `internal/query/project_state.go`
- `internal/query/stats_helpers.go`
- `internal/query/prompts.go`
- `internal/query/signal_errors.go`
- `internal/query/tools.go`
- `internal/query/messages.go`
- `tasks/gap-routine-architecture-analysis-god-package-internal-query.md`