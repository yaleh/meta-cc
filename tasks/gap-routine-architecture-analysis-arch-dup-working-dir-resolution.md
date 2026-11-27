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
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-dup-working-dir-resolution`（routine `architecture-analysis`，runId `architecture-analysis-1794418221808`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
处置结论：**修掉**（duplicate-with-drift → 单一实现）。新增 `locator.ResolveWorkingDir(workingDir string) (string, error)`，
实现 `workingDir` 非空则用之、为空则 `os.Getwd()`、最后 `filepath.Abs` 的单一回退；Getwd 失败向上返回错误（不再静默替换 `.`），
且**不**解析符号链接（需要物理路径的调用方保留自己的 `filepath.EvalSymlinks`/`physicalProjectPath` 步骤）。

替换的每一处副本（非测试产品代码）：
- `internal/mcp/executor/providerquery/provider_query.go`（ExecuteWithTimeRangeForProvider / ExecuteForSession claude 与 provider 分支 / executeIndexedContent，共 4 处）
- `internal/mcp/query/engine/query.go`（GetQueryFiles；原先 Getwd 失败静默 `cwd="."`）
- `internal/mcp/query/discovery/paths/paths.go`（ResolveProjectPath，保留其后的 EvalSymlinks）
- `internal/mcp/executor/querysessions/sessions.go`（HandleQuerySessions，保留 physicalProjectPath）
- `internal/provider/claude/provider.go`（ListSessions）
- `internal/provider/claude/discover.go`（findSessionFile）
- `internal/analysis/loader.go`（resolveLoadRequest；原先 Getwd 失败静默 `workingDir="."`；签名改为返回 error）
- `internal/mcp/pipeline/pipeline.go`（expandProviderContext）
- `internal/locator/locator.go`、`internal/locator/session_lookup.go`（包内同名副本 Locate / SessionDirectoryForScope 一并收敛）
- `internal/query/catalog/templates.go`（LoadTemplates 的 Getwd 副本）

实跑读数（worktree `gap-routine-architecture-analysis-arch-dup-working-dir-resolution`，基于 develop cff5132）：
- `go build ./...` → exit 0
- `go test ./internal/...` → exit 0（全 internal 包）
- `go test ./internal/locator/ -run TestResolveWorkingDir -v` → 4/4 PASS（EmptyUsesProcessCWD / ExplicitAbsolutePathIsClientOfAbs / RelativePathAnchoredAtCWD / DoesNotEvalSymlinks）
- `git grep -n "os.Getwd" -- '*.go' | grep -v _test.go` → 仅剩 `internal/locator/workingdir.go`（唯一产品实现）与 `internal/testutil/malformed_corpus.go`（test-only 支持包，import `testing`，按 "non-test product code" 排除；且 locator 同包测试已 import testutil，若其反向 import locator 会构成测试期 import cycle，故刻意保留）

## ADR-007 暗轴
该轴仍暗,理由:本任务为 Go 去重重构，无 L_D/L_G 训练或评测读数可报告

## Touches
- `internal/locator/workingdir.go`
- `internal/locator/workingdir_test.go`
- `internal/locator/locator.go`
- `internal/locator/session_lookup.go`
- `internal/mcp/executor/providerquery/provider_query.go`
- `internal/mcp/query/engine/query.go`
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/query/discovery/paths/paths.go`
- `internal/mcp/pipeline/pipeline.go`
- `internal/provider/claude/provider.go`
- `internal/provider/claude/discover.go`
- `internal/mcp/executor/querysessions/sessions.go`
- `internal/analysis/loader.go`
- `internal/query/catalog/templates.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-working-dir-resolution.md`

## Blocker

**2026-11-27T05:07:13.590Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=anti-drift: BASELINE-MISMATCH: merge target 'develop' is not a continuation of the project's default branch 'main' — 'develop' (aff5dda3) is NOT a continuation of the project's default branch 'main' (64ab763f) — it is 2 commit(s) behind and shares only an old merge base, so a task diff against it is meaningless.
  The develop...HEAD diff is therefore the mainline's divergence, NOT task gap-routine-architecture-analysis-arch-dup-working-dir-resolution's own work; no declaration of ## Touches can satisfy it. This is a BASELINE defect, not an out-of-declared write by the task.
  Remedy: `quay init --force --adopt-branch-model` (preserves the old tip as 'develop-pre-quay-init-<sha>' and re-points 'develop' at 'main'), then re-dispatch the task.
- run_id：wk-prod-anchor
- session_id：6c99081e-ce6a-4a1b-a12b-51c93283b15a
