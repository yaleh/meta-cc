---
id: gap-routine-architecture-analysis-dup-int-param-coercion
title: "architecture-analysis: Byte-identical 8-line map-key float64/int
  coercion is copied into internal/mcp/response because response cannot import
  executor/dispatch without a cycle (dis"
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
Byte-identical 8-line map-key float64/int coercion is copied into internal/mcp/response because response cannot import executor/dispatch without a cycle (dispatch -> internal/mcp/pipeline -> response), so the output-mode max_age_days path and the executor's limit handling can silently diverge.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793208343085` · ts `2026-10-28T17:25:43.085Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`getIntParam`、`GetIntParam`
- 涉及文件：
- `internal/mcp/response/output_manager.go:185`
- `internal/mcp/executor/dispatch/params.go:35`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move the Get*Param family into a leaf package (e.g. internal/mcp/params) imported by both packages and delete the local copy; AC: a single definition, go build ./... shows no new import path, tests green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-28T17:25:43.085Z

## Disposition
- 复核：2026-10-29 在 worktree `task/gap-routine-architecture-analysis-dup-int-param-coercion` 上比对 finding（routine `architecture-analysis`、runId `architecture-analysis-1793208343085`、verdict `confirmed`）：`internal/mcp/response/output_manager.go` 的 `getIntParam` 与 `internal/mcp/executor/dispatch/params.go` 的 `GetIntParam` 函数体逐字相同（float64→int、int、default 三个出口）；`internal/mcp/executor/params.go` 与 `cmd/mcp-server/executor.go` 的同名函数已是转调 dispatch 的薄包装，不构成第三份实现。缺陷成立。
- 处置：已修复（commit `2d36536`）。新增叶子包 `internal/mcp/params`，承载 Get*Param 全家族（String/Bool/Int/Float/BoolPtr/StringSlice）的唯一实现；`internal/mcp/executor/dispatch/params.go` 保留同名导出薄包装转调新包（既有调用方与子包无需改动），`internal/mcp/response/output_manager.go` 删除本地 `getIntParam` 改为调用 `params.GetIntParam`；随实现迁走的本地辅助测试改写为 `internal/mcp/params/params_test.go`，覆盖 float64/int/类型不符分支及全家族。
- 可核读数（worktree 内实跑）：
  - 单一实现：`grep -rn "args\[key\].(float64)" --include=*.go internal/ cmd/ | grep -v _test` → 仅 `internal/mcp/params/params.go`（GetIntParam、GetFloatParam 各一处）；`func GetIntParam` / `func getIntParam` 的其余命中（`internal/mcp/executor/dispatch/params.go:38`、`internal/mcp/executor/params.go:22`、`cmd/mcp-server/executor.go:72`）均为转调新包的薄包装。
  - 导入面：新包无内部依赖（`go list -f '{{join .Imports "\n"}}' ./internal/mcp/params | grep -c 'github.com/yaleh/meta-cc/internal'` → `0`），导入方仅 dispatch 与 response 两处，未新增第三方依赖、未成环（`dispatch -> pipeline -> response` 的既有方向不变，response 只新增向下的 `internal/mcp/params` 边）。
  - `go build ./...` → 通过。
  - `go test ./internal/mcp/params/... ./internal/mcp/response/... ./internal/mcp/executor/dispatch/... ./internal/mcp/executor/... ./cmd/mcp-server/...` → 全部 `ok`。
  - 未纳入的近似实现：`internal/analysis/service.go` 的 `intArg`/`intArgDefault` 语义不同（无 int 分支、且刻意区分「缺失」与显式 0），不属于本 finding 声明的字节级重复主体。
- Effect Prediction：重复主体已从两份收敛为一份（原两个编辑点消失），同 concept_key 复发条件随之消失。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-int-param-coercion`（routine `architecture-analysis`，runId `architecture-analysis-1793208343085`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Dark axis
- L_G internal/mcp/params: importFanIn=2 importFanOut=0 nonTestLOC=48 cycles=0 window=develop...HEAD

## Touches
- `internal/mcp/response/output_manager.go`
- `internal/mcp/executor/dispatch/params.go`
- `internal/mcp/response/output_manager_test.go`
- internal/mcp/params/params.go (new)
- internal/mcp/params/params_test.go (new)
- `tasks/gap-routine-architecture-analysis-dup-int-param-coercion.md`