---
id: gap-routine-architecture-analysis-dup-getstringparam-serialize
title: "architecture-analysis: Byte-identical 6-statement copy of
  params.GetStringParam inside a package that already imports internal/params
  (output_manager.go:13), while params.go:1-12 d"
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
Byte-identical 6-statement copy of params.GetStringParam inside a package that already imports internal/params (output_manager.go:13), while params.go:1-12 declares itself the single home precisely to prevent such copies.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794072555549` · ts `2026-11-07T17:29:15.549Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`getStringParam`、`GetStringParam`
- 涉及文件：
- `internal/mcp/response/serialize/adapter.go:130`
- `internal/params/params.go:18`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Delete the private helper and call paramspkg.GetStringParam; AC: no local getStringParam remains and go test ./internal/mcp/response/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-07T17:29:15.549Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-getstringparam-serialize`（routine `architecture-analysis`，runId `architecture-analysis-1794072555549`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 验证记录
- 复核：`internal/mcp/response/serialize/adapter.go` 第 129-135 行确有与 `internal/params/params.go:18` 逐字节相同的 `getStringParam`；同包 `output_manager.go:13` 已以 `paramspkg` 导入 `internal/params`，不存在导入环，故该副本无任何存在理由。
- 处置（修掉）：删除本地 helper，`AdaptResponse` 改调 `paramspkg.GetStringParam`；`adapter_test.go` 中只测该本地 helper 的两条断言随 helper 一并删除（同等行为由 `internal/params/params_test.go` 覆盖），测试函数更名 `TestGetSessionHash`。
- 复核命令与读数（worktree `task/gap-routine-architecture-analysis-dup-getstringparam-serialize`，commit `6021bc3`）：
  - `grep -rn "\bgetStringParam\b" --include=*.go internal/mcp/response/serialize/` → 零命中（exit 1）
  - `grep -rn "internal/params" --include=*.go internal/mcp/response/serialize/` → `adapter.go:12`、`output_manager.go:13` 均以 `paramspkg` 导入
  - `gofmt -l internal/mcp/response/serialize/` → 无输出
  - `go build ./...` → 成功
  - `go test ./internal/mcp/response/... ./internal/params/...` → 全绿（serialize 0.025s、params 0.003s，其余包 ok）
- 附带披露（未改，不属本 finding）：`cmd/mcp-server/executor.go:64` 另有一个同名 `getStringParam`，但它只是委托 `execpkg.GetStringParam` 的一行 wrapper，不是逐字节副本，故不在本任务处置面。
- 该轴仍暗,理由:本 finding 属 duplication 类，L_D/L_G 度量包级依赖环/负载，例行探针未产出该读数，且不在本任务交付面内。

## Touches
- `internal/mcp/response/serialize/adapter.go`
- `internal/mcp/response/serialize/adapter_test.go`
- `internal/params/params.go`
- `tasks/gap-routine-architecture-analysis-dup-getstringparam-serialize.md`