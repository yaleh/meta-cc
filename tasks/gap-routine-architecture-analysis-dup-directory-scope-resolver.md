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
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-directory-scope-resolver`（routine `architecture-analysis`，runId `architecture-analysis-1794072555549`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 处置
复核确认：两处解析器（`paths.GetDirectoryForScope` / `engine.GetQueryBaseDir`）函数体逐字相同，仅空结果文案不同（`no sessions found for project` vs `no sessions found for project: %s`）。

按 finding 的「move both to locator」备选方案修掉：

- 唯一实现移入 `locator.SessionDirectoryForScope`（locator 包本就拥有会话定位，天然归属）；
- `paths.GetDirectoryForScope` 与 `engine.GetQueryBaseDir` 各退化为一行委托；
- 空结果文案单源为带 projectPath 的 `no sessions found for project: %s`；
- 未在 discovery 与 engine 之间新增包依赖边（两者都只依赖 locator）；
- 新增 `internal/locator/session_project_test.go:TestSessionDirectoryForScope` 覆盖迁移后的实现（project/session 两种 scope 都解析到会话所在目录）。

复现读数（行首 `L_D` 形态，可复核）：

- L_D grep: scope_directory_resolver_bodies=1

核验命令与结果（在本任务 worktree 实跑，go1.24.9）：

```
go test ./internal/mcp/query/...                                  # ok（含 discovery/paths，全部通过）
go build ./internal/locator/... ./internal/mcp/query/...          # ok
go test ./internal/locator/... ./cmd/mcp-server/...               # ok
grep -rn "func SessionDirectoryForScope\|func GetDirectoryForScope\|func GetQueryBaseDir" --include=*.go .
# -> 1 处实体（locator.SessionDirectoryForScope）+ 2 处一行委托（paths / engine）
```

## Touches
- `internal/locator/session_lookup.go`
- `internal/locator/session_project_test.go`
- `internal/mcp/query/discovery/paths/paths.go`
- `internal/mcp/query/engine/query.go`
- `tasks/gap-routine-architecture-analysis-dup-directory-scope-resolver.md`

## Blocker

**2026-11-27T04:51:19.782Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=anti-drift: BASELINE-MISMATCH: merge target 'develop' is not a continuation of the project's default branch 'main' — 'develop' (a82d1337) is NOT a continuation of the project's default branch 'main' (5a365618) — it is 3 commit(s) behind and shares only an old merge base, so a task diff against it is meaningless.
  The develop...HEAD diff is therefore the mainline's divergence, NOT task gap-routine-architecture-analysis-dup-directory-scope-resolver's own work; no declaration of ## Touches can satisfy it. This is a BASELINE defect, not an out-of-declared write by the task.
  Remedy: `quay init --force --adopt-branch-model` (preserves the old tip as 'develop-pre-quay-init-<sha>' and re-points 'develop' at 'main'), then re-dispatch the task.
- run_id：wk-prod-anchor
- session_id：0027c917-11f1-40fb-8ff8-919f36cacb95
