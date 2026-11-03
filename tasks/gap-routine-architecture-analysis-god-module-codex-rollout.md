---
id: gap-routine-architecture-analysis-god-module-codex-rollout
title: "architecture-analysis: rollout.go is 950 lines with 32 func declarations
  and a 16-method turnBuilder (archguard summary methodCount=16); applyLegacy
  alone is 201 lines, inside the "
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
rollout.go is 950 lines with 32 func declarations and a 16-method turnBuilder (archguard summary methodCount=16); applyLegacy alone is 201 lines, inside the repo's largest package (internal/provider/codex: 2554 non-test LOC, 8 files, 43 funcs, 56 methods) that also owns listing dispatch and the sqlite backend.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793726857206` · ts `2026-11-03T17:27:37.206Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`applyLegacy`、`turnBuilder`、`applyNew`、`projectLegacyFields`
- 涉及文件：
- `internal/provider/codex/rollout.go:482`
- `internal/provider/codex/rollout.go:289`
- `internal/provider/codex/rollout.go:802`
- kind：`god-module`
- verdict：`confirmed`

## Requested action
Move rollout parsing into internal/provider/codex/rollout mirroring the existing appserver subpackage and split applyLegacy into per-event-type handlers; AC: no rollout file >400 lines, applyLegacy <=50 lines, go test ./internal/provider/codex/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-03T17:27:37.206Z

## Outcome
复核（2026-11-04）确认 finding 属实：develop 上 `rollout.go` 为 950 行、32 个顶层 func、`applyLegacy` 201 行、`turnBuilder` 16 个方法。按 Requested action 已拆分：

- 新建 `internal/provider/codex/rollout` 子包（镜像 `appserver`），承接事件流状态机：`parse.go`（schema 探测 + `ParseFile`）、`builder.go`（turnBuilder / flush / legacy 字段投影）、`items.go`（item/token/时间戳辅助）、`legacy.go`（legacy 分发 + 逐事件类型 handler）、`new.go`（dot-schema 分发 + handler）。
- `applyLegacy` 从 201 行降为 26 行：只做 `switch event.Type` 分发，每个事件类型一个 handler（turn_context / event_msg / response_item / compacted / world_state / turn_aborted / session_end）。
- `internal/provider/codex/rollout.go` 仅保留 rollout 路径解析与发现（`RolloutPath` / `ErrRolloutPathUnavailable` / `indexRolloutPaths` / `resolveRolloutPath`），因为这部分依赖 codex 包的 SQLite/discovery 层；依赖方向单向 codex -> rollout，不构成环。
- 测试随实现移入子包并拆为 4 个文件（每文件 <=393 行）。

验证读数（全部在任务 worktree 实跑）：
- `no rollout file >400 lines`：`internal/provider/codex/rollout.go`=199；子包最大生产文件 `legacy.go`=247；子包最大测试文件 `legacy_events_test.go`=393。
- `applyLegacy <=50 lines`：26。
- `go test ./internal/provider/codex/...`：codex / appserver / rollout 三包全部 ok。
- `go build ./...` 通过；`go test ./internal/provider/... ./internal/mcp/executor/...` 通过。

- L_G internal/provider/codex: rollout_max_file_lines=199 (was 950) applyLegacy_lines=26 (was 201) max_rollout_prod_lines=247 codex_root_non_test_loc=1803 (was 2554) rollout_prod_files=5

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-module-codex-rollout`（routine `architecture-analysis`，runId `architecture-analysis-1793726857206`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/rollout.go`
- `internal/provider/codex/rollout_test.go`
- `internal/provider/codex/rollout/parse.go` (new)
- `internal/provider/codex/rollout/builder.go` (new)
- `internal/provider/codex/rollout/items.go` (new)
- `internal/provider/codex/rollout/legacy.go` (new)
- `internal/provider/codex/rollout/new.go` (new)
- `internal/provider/codex/rollout/parse_test.go` (new)
- `internal/provider/codex/rollout/legacy_events_test.go` (new)
- `internal/provider/codex/rollout/legacy_values_test.go` (new)
- `internal/provider/codex/rollout/new_test.go` (new)
- `tasks/gap-routine-architecture-analysis-god-module-codex-rollout.md`
