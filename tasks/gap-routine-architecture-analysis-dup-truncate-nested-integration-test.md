---
id: gap-routine-architecture-analysis-dup-truncate-nested-integration-test
title: "architecture-analysis: Byte-identical 37-line test function declared in
  both cmd/mcp-server and internal/mcp/filters; the cmd-level copy re-tests the
  library function instead of ha"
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
Byte-identical 37-line test function declared in both cmd/mcp-server and internal/mcp/filters; the cmd-level copy re-tests the library function instead of handler wiring.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795998266498` · ts `2026-11-30T00:24:26.498Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`TestTruncateMessageContent_NestedStructure`
- 涉及文件：
- `cmd/mcp-server/filters_test.go:434`
- `internal/mcp/filters/filters_test.go:95`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Delete the cmd/mcp-server copy or reduce it to a handler-level assertion; AC: one definition remains and `go test ./cmd/mcp-server/... ./internal/mcp/filters/...` passes.

结论：删除 cmd/mcp-server 侧副本。`cmd/mcp-server/filters.go` 的 `TruncateMessageContent` 是 `filterspkg.TruncateMessageContent` 的纯透传包装，且无任何 handler 调用它，所以 cmd 侧的 nested 用例只是重复测库函数；nested 行为保留在 `internal/mcp/filters/filters_test.go:95` 的唯一一份定义里，cmd 包保留其委托/不可变性覆盖。

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-30T00:24:26.498Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-truncate-nested-integration-test`（routine `architecture-analysis`，runId `architecture-analysis-1795998266498`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
- 处置：`grep -rn "func TestTruncateMessageContent_NestedStructure"` 修复前两处、修复后仅剩 `internal/mcp/filters/filters_test.go:95` 一处（`definitions_remaining=1`）。
- 判据实跑：`go test ./cmd/mcp-server/... ./internal/mcp/filters/...` → `ok github.com/yaleh/meta-cc/cmd/mcp-server 3.716s`；`ok github.com/yaleh/meta-cc/internal/mcp/filters 0.045s`。
- L_D code:doc ratio: docLines=0 codeLines=44 ratio=0.000 verdict=PASS（`phase-declare --ld-reading`，numstat = `git diff --numstat develop..HEAD`，唯一改动为 `cmd/mcp-server/filters_test.go`）
- L_G 该轴仍暗,理由:archguard-runner 对本仓库六个 scope 全部 NOT EVALUATED（meta-cc 是 Go 仓库，无可读的 packages/*/src 产物），无法产出 cycles 读数
- 载体记录文件 `.quay/routine-findings.jsonl` 为 routine 的只读证据源（`.quay/` 整体未跟踪），处置结论即上述代码修改，不再回写 findings 文件。

## Touches
- `cmd/mcp-server/filters_test.go`
- `internal/mcp/filters/filters_test.go`
- `tasks/gap-routine-architecture-analysis-dup-truncate-nested-integration-test.md`
