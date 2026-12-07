---
id: gap-routine-architecture-analysis-dup-path-physicalization-symlink
title: "architecture-analysis: 0.866 similarity over 46/51 tokens:
  querysessions.physicalProjectPath (Abs+EvalSymlinks+fallback) and
  paths.ResolveProjectPath (ResolveWorkingDir+EvalSymlink"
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
0.866 similarity over 46/51 tokens: querysessions.physicalProjectPath (Abs+EvalSymlinks+fallback) and paths.ResolveProjectPath (ResolveWorkingDir+EvalSymlinks+fallback) encode the same physical-path policy twice for silent-empty alias bugs, and loader.go:163 re-Abs's a workingDir that resolveLoadRequest already normalized via locator.ResolveWorkingDir.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796603188289` · ts `2026-12-07T00:26:28.289Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`physicalProjectPath`、`ResolveProjectPath`、`ResolveWorkingDir`
- 涉及文件：
- `internal/mcp/executor/querysessions/sessions.go:256`
- `internal/mcp/query/discovery/paths/paths.go:25`
- `internal/analysis/loader.go:163`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Add locator.PhysicalPath(path string) (Abs+EvalSymlinks+fallback) and delegate both sites to it; drop the redundant Abs at loader.go:163. AC: no filepath.EvalSymlinks outside internal/locator in non-test product code, loader.go uses req.workingDir directly, the alias==physical regression for query_sessions default/cwd and get_session_directory still passes, and go test ./internal/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-07T00:26:28.289Z

## Implementation
- 新增 `internal/locator/physicalpath.go`：`PhysicalPath(path string) string` = `filepath.Abs`（顺带 Clean）→ `filepath.EvalSymlinks`，解析失败时回退到 Abs'd/original 路径（与 `locator.PathToHash` 的回退一致）。这是物理路径策略的唯一实现。
- `querysessions.HandleQuerySessions` 的 `projectPath` 与显式 `cwd` 两处都改为调用 `locator.PhysicalPath`；删除了重复的 `physicalProjectPath` helper。
- `discovery/paths.ResolveProjectPath` 保留 `ResolveWorkingDir`（working_dir → os.Getwd → Abs）这一半，物理化那一半委托给 `locator.PhysicalPath`。
- `analysis.loader.loadProviderData` 直接使用 `req.workingDir`：`resolveLoadRequest` 已经用 `locator.ResolveWorkingDir` 归一化过，第二次 `filepath.Abs` 是同一策略的重复编码，已删除。
- 新增 `internal/locator/physicalpath_test.go`（Abs / symlink / nonexistent-fallback 三条契约）与 `internal/locator/physicalpath_guard_test.go`（若有非测试产品代码在 `internal/locator` 之外重新写 `filepath.EvalSymlinks` 即红；含 `TestFindEvalSymlinksOffenders_PositiveControl` 正控，防止守卫空转）。

## Evidence
- 实现提交：`5eda983`（`refactor: centralize physical-path normalization in locator.PhysicalPath`）。
- 无替代实现：`grep -rn 'filepath\.EvalSymlinks(' internal --include='*.go' | grep -v '_test.go' | grep -v '/internal/locator/'` 仅命中 `internal/testutil/malformed_corpus.go:164`；该包 import `testing` 且只被 `*_test.go` 使用，属测试支撑代码。非测试产品代码在 `internal/locator` 之外 = 0，并由 `TestEvalSymlinksOnlyInLocator` 机械强制。
- `loader.go:163` 现状：`projectPath := req.workingDir`（无 `filepath.Abs`）。
- `go test ./internal/locator/... ./internal/mcp/query/discovery/paths/... ./internal/analysis/...` → ok（三个包全绿）。
- `go test ./internal/mcp/executor/ -run 'TestQuerySessions_SymlinkedAliasMatchesPhysical|TestPathTakingEntryPoints_AliasEqualsPhysical|TestCodexPathTakingEntryPoints_AliasEqualsPhysical' -v` → PASS：query_sessions default 与 explicit-cwd 两臂、query_session_content、analyze_errors、get_session_directory、Codex 两个入口的 alias 与 physical 结果逐一相等。
- `go test ./internal/...` → exit 0，全部包 `ok`。
- ADR-007 L_D 读数（仅本任务自身 delta `8963e88..HEAD`，`phase-declare.js --ld-reading --numstat-file`）：
- L_D phase-declare: docLines=0 codeLines=287 ratio=0 verdict=PASS

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-path-physicalization-symlink`（routine `architecture-analysis`，runId `architecture-analysis-1796603188289`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/locator/physicalpath.go`
- `internal/locator/physicalpath_test.go`
- `internal/locator/physicalpath_guard_test.go`
- `internal/mcp/executor/querysessions/sessions.go`
- `internal/mcp/query/discovery/paths/paths.go`
- `internal/analysis/loader.go`
- `tasks/gap-routine-architecture-analysis-dup-path-physicalization-symlink.md`