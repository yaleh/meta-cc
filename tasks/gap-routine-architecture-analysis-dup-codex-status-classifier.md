---
id: gap-routine-architecture-analysis-dup-codex-status-classifier
title: 'architecture-analysis: The 7-line body is byte-identical in two packages
  (switch over "", "completed", "success", "ok" returning false, default true),
  so a success status added for'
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
The 7-line body is byte-identical in two packages (switch over "", "completed", "success", "ok" returning false, default true), so a success status added for the codex provider must be edited in both places or provider and session-normalization disagree about which records are errors.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793208343085` · ts `2026-10-28T17:25:43.085Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`isErrorStatus`、`isCodexErrorStatus`
- 涉及文件：
- `internal/provider/codex/rollout.go:934`
- `internal/session/normalize.go:355`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Hoist one exported predicate (internal/provider/codex or internal/types) and have both call sites use it; AC: grep for the literal case list returns exactly one definition and go test ./internal/provider/... ./internal/session/... is green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-28T17:25:43.085Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-codex-status-classifier`（routine `architecture-analysis`，runId `architecture-analysis-1793208343085`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Disposition
已修（不是「已注意到」）。

- 复核：重读 `.quay/routine-findings.jsonl` 中 `findingId=dup-codex-status-classifier`（routine `architecture-analysis`，runId `architecture-analysis-1793208343085`，ts `2026-10-28T17:25:43.085Z`），`verdict=confirmed`，`dupKind=duplication`，`symbols=[isErrorStatus, isCodexErrorStatus]`，两处定义确实逐字相同 —— finding 成立。
- 处置方式：把逐字相同的 7 行判别式提升为 `internal/types.IsErrorStatus`（`internal/types/status.go`），`internal/provider/codex/rollout.go` 的两个调用点与 `internal/session/normalize.go` 的调用点改为引用它，两处本地副本删除；谓词正文逐字未变 ⇒ 行为等价。
- 落地提交：`f2cf8d8` `refactor(types): hoist the shared error-status predicate`（任务分支 `task/gap-routine-architecture-analysis-dup-codex-status-classifier`）。
- 复核读数（在任务 worktree 内实跑）：
  - 字面 case 表 `case "", "completed", "success", "ok":` 在全部 `.go` 中命中 1 处（`internal/types/status.go:13`）⇒ 「只剩一个定义」成立。
  - 旧符号 `isErrorStatus` / `isCodexErrorStatus` 在 `.go` 中已无任何引用。
  - `go test ./internal/provider/... ./internal/session/...` 全绿；另跑 `./internal/types/...`（新增谓词单测）亦绿。
  - `go build ./...` 与 `go vet ./internal/types/ ./internal/session/ ./internal/provider/codex/` 均无输出。
- 落点选择：选 `internal/types` 而非 `internal/provider/codex`——`internal/types` 仅依赖标准库，两个调用方引入它不产生新的包间环；若放 codex，则 `internal/session` 会新增一条到 provider 层的上行边。

## Readings
- L_D docLines=0 codeLines=75 ratio=0.000 verdict=PASS window=develop...HEAD（源码提交窗口，不含 task_write 追加的任务记录文件；phase-declare --ld-reading）

## Touches
- `internal/provider/codex/rollout.go`
- `internal/session/normalize.go`
- `internal/types/status.go` (new)
- `internal/types/status_test.go` (new)
- `tasks/gap-routine-architecture-analysis-dup-codex-status-classifier.md`
