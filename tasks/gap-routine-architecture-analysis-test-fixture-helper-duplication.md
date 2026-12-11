---
id: gap-routine-architecture-analysis-test-fixture-helper-duplication
title: "architecture-analysis: Independent normalized-body scan (the archguard
  duplicate reader covered only 1 file) finds 3 byte-identical helper pairs plus
  5 Type-2 test clones, duplicat"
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
Independent normalized-body scan (the archguard duplicate reader covered only 1 file) finds 3 byte-identical helper pairs plus 5 Type-2 test clones, duplicating fixture construction across packages; test-only, no production body duplicates were found.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796948877829` · ts `2026-12-11T00:27:57.829Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`makeToolCalls`、`makeFileToolResultEntry`、`writeFile`、`writeAgyMCPFile`
- 涉及文件：
- `internal/analyzer/testutil_test.go:6`
- `internal/analyzer/quality/testutil_test.go:6`
- `internal/analyzer/provenance_helpers_test.go:46`
- `internal/analyzer/editseq/edit_sequences_test.go:138`
- `internal/provider/agy/provider_test.go:490`
- `cmd/mcp-server/agy_integration_test.go:85`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move makeToolCalls/makeFileToolResultEntry and the writeFile/writeAgyMCPFile pair into internal/testutil (already imported by 10 packages); AC: each named helper has exactly one definition and make test passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-11T00:27:57.829Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `test-fixture-helper-duplication`（routine `architecture-analysis`，runId `architecture-analysis-1796948877829`）所描述的问题被复核并处置
  - 复核：finding 列出的 6 个文件逐一确认存在重复定义（`makeToolCalls`×2、`makeFileToolUseEntry`×2、`makeFileToolResultEntry`×2、`buildEntries`×2、`writeFile`×1、`writeAgyMCPFile`×1）。
  - 处置：新增 `internal/testutil/session_fixtures.go`，导出 `MakeToolCalls` / `MakeFileToolUseEntry` / `MakeFileToolResultEntry` / `BuildEntries` / `WriteFile`；6 个 finding 文件删除本地定义并改为调用共享实现（`internal/analyzer/editseq/edit_sequences_test.go` 仅保留一个把 `[]toolCallSpec` 转成 `[]testutil.ToolCallSpec` 的薄适配器，`makeToolCallsSlice` 是不同签名的另一 helper，非重复体）。
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案
  - 已修掉。可核读数（worktree `task/gap-routine-architecture-analysis-test-fixture-helper-duplication`，impl commit `cd69c36`）：
    - `grep -rn "^func makeToolCalls\|^func makeFileToolUseEntry\|^func makeFileToolResultEntry\|^func writeAgyMCPFile\|^func writeFile" <finding 的 6 个文件>` → 0 命中（仅剩适配器 `buildEntries` 与不同签名的 `makeToolCallsSlice`）。
    - `grep -rn "^func MakeToolCalls\|^func MakeFileToolUseEntry\|^func MakeFileToolResultEntry\|^func BuildEntries\|^func WriteFile" internal/testutil/` → 5 个函数，各 1 个定义（`session_fixtures.go:21/35/60/83/94`）。
    - `make test` → exit 0（合并 develop 后再跑一次仍 exit 0）；`go vet` 受影响包 → exit 0。
    - `anti-drift-touches-check.js --merge-target develop` → `ANTI-DRIFT OK ... 11 actual file(s), all within declared Touches`。

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑
  - 本任务的实现与验证全部由派发链 worker 执行，探针未代跑。

## Dark Axis
- L_G duplicate-fixture-helper-defs: before=10 after=6
- L_D doc-code-delta: doc_files=0 code_files=10

## Touches
- `internal/testutil/session_fixtures.go`
- `internal/analyzer/testutil_test.go`
- `internal/analyzer/quality/testutil_test.go`
- `internal/analyzer/quality/quality_analysis_test.go`
- `internal/analyzer/provenance_helpers_test.go`
- `internal/analyzer/provenance_enforcement_test.go`
- `internal/analyzer/editseq/edit_sequences_test.go`
- `internal/analyzer/editseq/edit_sequences_phase_test.go`
- `internal/provider/agy/provider_test.go`
- `cmd/mcp-server/agy_integration_test.go`
- `tasks/gap-routine-architecture-analysis-test-fixture-helper-duplication.md`
