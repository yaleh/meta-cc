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

## 验证记录
- 复核（2026-11-27）：finding 为真。拆分前实测 `internal/provider/codex`（直接目录、非测试 .go、非递归）为 8 files / 1,807 non-test LOC / 20 distinct imports，与 finding 的 1,190 LOC / 21 imports 同量级（finding 快照后又增加了 rollout/filter 相关工作，读数变大而非变小；阈值仍是 1,000 LOC / 10 imports）。
- 处置：**已修掉**。按 Requested action 拆分：
  - SQLite 状态库 → `internal/provider/codex/store`（`sqlite.go` → `store/store.go`；`SQLiteSchemaError` 改为 `store.SchemaError`，`ErrSessionNotFound` 移入 store）。
  - app-server 后端编排 → `internal/provider/codex/appserver`（`appserver_provider.go` → `appserver/backend.go`：`Backend`/`NewBackend`/`NewBackendWithSource`/`NewBackendWithConnector`、`ThreadSource`、`KnownSourceKinds` 导出）。
  - rollout 发现与 rollout-path 解析、files-backend 编排 → `internal/provider/codex/files`（`raw_discovery.go` → `files/discovery.go`，`rollout.go` → `files/rollout.go`，`files/backend.go` 承载 SQLite 候选循环 + rollout fallback）。
  - `provider.go` 只剩 facade：`Provider`、mode 选择、`dispatch`、circuit breaker、warning 汇总；`RolloutPath`/`ErrRolloutPathUnavailable`/`KnownSourceKinds`/`ThreadSource` 在 `aliases.go` 与 `provider_testsupport.go` 保持原公开面。
- 拆包后读数（同一口径：`internal/provider/codex` 直接目录非测试 .go）：4 files / **591 non-test LOC** / **10 distinct imports** —— 满足 <=1,000 LOC 且 <=10 imports。
- 实跑：`gofmt -l`（无输出）、`go build ./...`（exit 0）、`go vet ./internal/provider/codex/...`（无输出）、`go test -count=1 ./internal/provider/codex/...`（codex / appserver / rollout / store 全部 ok，files 无测试文件）、`go test -count=1 ./internal/provider/rawfiles/... ./internal/mcp/executor/...`（全部 ok）。
- 提交：`ceaad30 refactor(codex): split store/appserver backends out of the codex package`（26 paths：13 files added/renamed-in, 8 deleted/renamed-out, 5 modified；不含本任务文件）。
- L_D codex-god-package: docLines=0 codeLines=1147 ratio=0 flagged=false window=2d958f4...HEAD
- L_G 轴：`archguard-runner` 的六个 scope 指向 quay 仓路径（packages/quay/src 等），在本仓全部 not-evaluated；本任务只记录可读的 L_D 读数，不声称 L_G。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-god-package-codex-backends`（routine `architecture-analysis`，runId `architecture-analysis-1794245388971`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/aliases.go`
- `internal/provider/codex/appserver/backend.go`
- `internal/provider/codex/appserver/backend_helper_process_test.go`
- `internal/provider/codex/appserver/backend_regression_test.go`
- `internal/provider/codex/appserver/backend_test.go`
- `internal/provider/codex/appserver_fake_test.go`
- `internal/provider/codex/appserver_helper_process_test.go`
- `internal/provider/codex/appserver_provider.go`
- `internal/provider/codex/appserver_provider_regression_test.go`
- `internal/provider/codex/appserver_provider_test.go`
- `internal/provider/codex/context_turns_appserver_test.go`
- `internal/provider/codex/errors.go`
- `internal/provider/codex/files/backend.go`
- `internal/provider/codex/files/discovery.go`
- `internal/provider/codex/files/rollout.go`
- `internal/provider/codex/provider.go`
- `internal/provider/codex/provider_dispatch_test.go`
- `internal/provider/codex/provider_filtered_test.go`
- `internal/provider/codex/provider_testsupport.go`
- `internal/provider/codex/raw_discovery.go`
- `internal/provider/codex/rollout.go`
- `internal/provider/codex/rollout_contract_test.go`
- `internal/provider/codex/sqlite.go`
- `internal/provider/codex/sqlite_test.go`
- `internal/provider/codex/store/store.go`
- `internal/provider/codex/store/store_test.go`
- `tasks/gap-routine-architecture-analysis-arch-god-package-codex-backends.md`

## Blocker

**2026-11-27T04:51:03.899Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=anti-drift: BASELINE-MISMATCH: merge target 'develop' is not a continuation of the project's default branch 'main' — 'develop' (a82d1337) is NOT a continuation of the project's default branch 'main' (c6bde649) — it is 2 commit(s) behind and shares only an old merge base, so a task diff against it is meaningless.
  The develop...HEAD diff is therefore the mainline's divergence, NOT task gap-routine-architecture-analysis-arch-god-package-codex-backends's own work; no declaration of ## Touches can satisfy it. This is a BASELINE defect, not an out-of-declared write by the task.
  Remedy: `quay init --force --adopt-branch-model` (preserves the old tip as 'develop-pre-quay-init-<sha>' and re-points 'develop' at 'main'), then re-dispatch the task.
- run_id：wk-prod-anchor
- session_id：4b521e7e-1413-4e82-9acc-4ef19171b294
