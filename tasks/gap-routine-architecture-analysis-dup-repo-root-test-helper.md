---
id: gap-routine-architecture-analysis-dup-repo-root-test-helper
title: "architecture-analysis: Both 15-line helpers resolve the repo root with
  the same body (os.Getwd -> filepath.Abs(../..) -> os.Stat(go.mod)); only the
  error text differs, and they are"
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
Both 15-line helpers resolve the repo root with the same body (os.Getwd -> filepath.Abs(../..) -> os.Stat(go.mod)); only the error text differs, and they are live at 2 and 10 call sites respectively.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796171107276` · ts `2026-12-02T00:25:07.276Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`docsRepoRoot`、`repoRoot`
- 涉及文件：
- `cmd/mcp-server/docs_tool_examples_test.go:45`
- `internal/release/consistency_test.go:28`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move to internal/testutil.RepoRoot(t) and replace both definitions; AC: single definition remains and go test ./cmd/mcp-server/... ./internal/release/... is green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-02T00:25:07.276Z

## Disposition
- 复核：2026-12-02 在 `task/gap-routine-architecture-analysis-dup-repo-root-test-helper` 上逐字比对 finding（routine `architecture-analysis`，runId `architecture-analysis-1796171107276`）：`cmd/mcp-server/docs_tool_examples_test.go:45` 的 `docsRepoRoot` 与 `internal/release/consistency_test.go:28` 的 `repoRoot` 均为同一 15 行函数体（os.Getwd → filepath.Abs(../..) → os.Stat(go.mod)），仅错误文案不同；调用点为 2 处与 10 处（后者含 `internal/release/host_marker_test.go`、`internal/release/doc_contract_test.go` 的跨文件调用），缺陷成立。
- 处置：已修复。新增 `internal/testutil/reporoot.go` 的 `RepoRoot(t testing.TB)` 为唯一实现；删除上述两处定义，`cmd/mcp-server` 与 `internal/release` 全部调用点改为 `testutil.RepoRoot(t)`；新增 `internal/testutil/reporoot_test.go`，断言其解析出含 go.mod 的绝对模块根。
- 可核读数：`grep -rn --include="*.go" -E '^func (RepoRoot|docsRepoRoot|repoRoot)\(' . | wc -l` → `1`（仅 `internal/testutil/reporoot.go`）；`grep -rn --include="*.go" -E 'docsRepoRoot|func repoRoot' .` → 无命中。`go test ./cmd/mcp-server/... ./internal/release/... ./internal/testutil/...` → 三个包全部 `ok`。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-repo-root-test-helper`（routine `architecture-analysis`，runId `architecture-analysis-1796171107276`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Dark axis
- 该轴仍暗,理由:本次为测试辅助函数去重，不改变模块分层或依赖图，无 L_D/L_G 读数。

## Touches
- `cmd/mcp-server/docs_tool_examples_test.go`
- `internal/release/consistency_test.go`
- `internal/release/host_marker_test.go`
- `internal/release/doc_contract_test.go`
- `internal/testutil/reporoot.go` (new)
- `internal/testutil/reporoot_test.go` (new)
- `tasks/gap-routine-architecture-analysis-dup-repo-root-test-helper.md`