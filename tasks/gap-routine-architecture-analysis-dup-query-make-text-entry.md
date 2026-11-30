---
id: gap-routine-architecture-analysis-dup-query-make-text-entry
title: "architecture-analysis: Byte-identical 11-line SessionEntry text fixture
  duplicated across two internal/query test packages."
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
Byte-identical 11-line SessionEntry text fixture duplicated across two internal/query test packages.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795998266498` · ts `2026-11-30T00:24:26.498Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`makeTextEntry`
- 涉及文件：
- `internal/query/reexport_test.go:107`
- `internal/query/resources/resources_test.go:75`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move makeTextEntry into internal/testutil as an exported fixture and delete both copies; AC: one definition remains and `go test ./internal/query/...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-30T00:24:26.498Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-query-make-text-entry`（routine `architecture-analysis`，runId `architecture-analysis-1795998266498`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/reexport_test.go`
- `internal/query/resources/resources_test.go`
- `internal/testutil/session_entries.go`
- `internal/testutil/session_entries_test.go`
- `tasks/gap-routine-architecture-analysis-dup-query-make-text-entry.md`

## Evidence
处置结论：**修掉（deduplicated）**。两份逐字相同的 `makeTextEntry`（各 11 行：签名 + body）已删除，
改为 `internal/testutil.TextEntry` 单一导出的 fixture；两个测试包改为 `testutil.TextEntry(...)` 调用。

- 复核：finding 在 develop 当前树上真实存在 —— `internal/query/reexport_test.go:107` 与
  `internal/query/resources/resources_test.go:75` 各有一份逐字相同的定义（非陈旧快照）。
- 单一实现：`grep -rn "func makeTextEntry\|func TextEntry" --include=*.go .` 仅命中
  `internal/testutil/session_entries.go:10:func TextEntry(...)`；`makeTextEntry` 零命中。
- 实跑（worktree，go toolchain go1.24.9）：`go test ./internal/query/... ./internal/testutil/...` 全绿
  （query、query/catalog、query/common、query/engine、query/files、query/resources、query/signals、
  query/stats、query/stream、testutil）；`go build ./...` exit 0；`gofmt -l` 无输出。
- 新 fixture 自带用例 `internal/testutil/session_entries_test.go`（envelope + message + content block 三面）。

该轴仍暗,理由:本任务 goal_ac 为空、无 L_D/L_G 数值轴读数可产，只有任务级 AC 证据
