---
id: gap-routine-architecture-analysis-cycle-ftsindex-provider
title: "architecture-analysis: Subsystem SCC internal/ftsindex <->
  internal/provider: ftsindex imports provider/projection only for SearchStrings
  (itembody.go:71) while provider/records Bu"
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
Subsystem SCC internal/ftsindex <-> internal/provider: ftsindex imports provider/projection only for SearchStrings (itembody.go:71) while provider/records BuildIndexedContent imports ftsindex (indexed_content.go:17); verified in the current tree, `go list -deps ./internal/ftsindex` contains internal/provider/projection and `go list -deps ./internal/provider/...` contains internal/ftsindex (1 each).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793899680741` · ts `2026-11-05T17:28:00.741Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`SearchStrings`、`BuildIndexedContent`、`rawSearchableText`
- 涉及文件：
- `internal/ftsindex/itembody.go:8`
- `internal/ftsindex/itembody.go:71`
- `internal/provider/records/indexed_content.go:8`
- `internal/provider/records/indexed_content.go:17`
- kind：`cycle`
- verdict：`confirmed`

## Requested action
Move SearchStrings (with Contents/Tostring/toolInput) into the leaf internal/conversation and have ftsindex call it there; AC: `go list -deps ./internal/ftsindex | grep internal/provider` is empty and `go test ./internal/ftsindex/... ./internal/provider/...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-05T17:28:00.741Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `cycle-ftsindex-provider`（routine `architecture-analysis`，runId `architecture-analysis-1793899680741`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
- 复核（2026-11-06，worktree `gap-routine-architecture-analysis-cycle-ftsindex-provider`，基线 develop `74f48b9`）：`SearchStrings` 由 `internal/provider/projection` 迁至叶子包 `internal/conversation`（连同 `Contents`/`Tostring`/`toolInput`），`internal/ftsindex/itembody.go` 改为调用 `conversation.SearchStrings`；`provider/records.Normalize` 及其一致性测试同步改调用 conversation；迁空后的 `internal/provider/projection` 包删除。
- AC 判据 1：`go list -deps ./internal/ftsindex | grep internal/provider` → 无输出（修复前为 `internal/provider/projection`）。
- AC 判据 2：`go test ./internal/ftsindex/... ./internal/provider/... ./internal/conversation/...` → 9 个包全部 `ok`（含 ftsindex、provider 全部子包与 conversation）。
- DoD 判据：以上两条命令均在本 worktree 实跑，非转述；探针只负责立案，修复由本次派发链执行。
- 单向化复测：`go list -deps ./internal/provider/... | grep internal/ftsindex` → 1 条（`internal/provider/records`），只剩 provider→ftsindex 单向边，SCC 消失。
- L_G: internal/ftsindex→internal/provider deps=0 (was 1); internal/provider→internal/ftsindex deps=1; scc=0; window=develop...HEAD
- 变更文件：`internal/conversation/content.go`（新）、`internal/conversation/content_test.go`（新）、`internal/provider/projection/search.go`（删除）、`internal/provider/projection/search_test.go`（删除）、`internal/provider/records/records.go`、`internal/provider/records/search_projection_test.go`、`internal/ftsindex/itembody.go`。

## Touches
- `internal/ftsindex/itembody.go`
- `internal/provider/records/indexed_content.go`
- `internal/conversation/content.go`
- `internal/conversation/content_test.go`
- `internal/provider/records/records.go`
- `internal/provider/records/search_projection_test.go`
- `internal/provider/projection/search.go`
- `internal/provider/projection/search_test.go`
- `tasks/gap-routine-architecture-analysis-cycle-ftsindex-provider.md`