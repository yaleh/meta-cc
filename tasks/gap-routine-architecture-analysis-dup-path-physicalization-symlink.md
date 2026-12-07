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

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-path-physicalization-symlink`（routine `architecture-analysis`，runId `architecture-analysis-1796603188289`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/querysessions/sessions.go`
- `internal/mcp/query/discovery/paths/paths.go`
- `internal/analysis/loader.go`
- `tasks/gap-routine-architecture-analysis-dup-path-physicalization-symlink.md`