---
id: gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params
title: "architecture-analysis: Subsystem SCC internal/analysis <-> internal/mcp:
  6 analysis files import internal/mcp/params (77 LOC, 6 arg getters) while
  internal/mcp/executor/dispatch im"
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
Subsystem SCC internal/analysis <-> internal/mcp: 6 analysis files import internal/mcp/params (77 LOC, 6 arg getters) while internal/mcp/executor/dispatch imports internal/analysis, so the domain layer cannot compile or be tested without the transport subtree.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793813276394` · ts `2026-11-04T17:27:56.394Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`GetStringParam`、`GetBoolParam`、`GetIntParam`、`NewDefaultAnalysisService`、`AnalysisService`
- 涉及文件：
- `internal/analysis/bugs.go:9`
- `internal/analysis/loader.go:13`
- `internal/analysis/techdebt.go:8`
- `internal/analysis/sequences.go:10`
- `internal/mcp/executor/dispatch/analyzer.go:3`
- `internal/mcp/executor/dispatch/dispatch.go:15`
- kind：`cycle`
- verdict：`confirmed`

## Requested action
Move internal/mcp/params to a neutral package (e.g. internal/args) and repoint both sides; AC: `go list -deps ./internal/analysis | grep internal/mcp` is empty and `go build ./... && go test ./...` pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-04T17:27:56.394Z

## 处置 (verified 2026-11-05)
复核：在 develop 基线 `f3d4cea` 上，`go list -deps ./internal/analysis | grep internal/mcp` 命中
`github.com/yaleh/meta-cc/internal/mcp/params`，且 `internal/mcp/executor/dispatch/{analyzer,dispatch}.go`
import `internal/analysis` ⇒ 领域层确实反向依赖 MCP 传输子树，finding 属实。

修复：把叶子包 `internal/mcp/params` 移到中性的 `internal/params`（包名仍为 `params`，调用点只改 import
路径；刻意不用 `internal/args`，因为 `args` 是各 handler 的 `map[string]interface{}` 形参名，会遮蔽包名）。
重指全部 9 个导入位置：`internal/analysis/{aggregates,bugs,loader,sequences,service,service_time_range_test,techdebt,timeline}.go`、
`internal/mcp/executor/dispatch/params.go`、`internal/mcp/response/serialize/output_manager.go`；删除
`internal/mcp/params/`。实现 commit `192d083`。

AC 读数（实跑）：
- `go list -deps ./internal/analysis | grep internal/mcp` → 无输出（exit 1，AC 要求的「为空」）。
- `go build ./...` → exit 0。
- `go test ./...` → 全部 `ok`，无 `FAIL`（完整 `go test ./...`，非 scoped）。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `subsystem-cycle-analysis-mcp-params`（routine `architecture-analysis`，runId `architecture-analysis-1793813276394`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## ADR-007 axis record
- L_G subsystem=internal/analysis<->internal/mcp: analysis_to_mcp_edges=0 shared_scc=0 bucket_nodes=19
  Measured over `go list -json ./internal/...` folded to `internal/<bucket>`: the analysis bucket's edges
  no longer contain `internal/mcp`, so the two buckets no longer share an SCC. The two remaining
  non-trivial bucket SCCs are `internal/analyzer<->internal/query` and
  `internal/ftsindex<->internal/provider`; neither contains `internal/analysis`.

## Touches
- `internal/analysis/aggregates.go`
- `internal/analysis/bugs.go`
- `internal/analysis/loader.go`
- `internal/analysis/sequences.go`
- `internal/analysis/service.go`
- `internal/analysis/service_time_range_test.go`
- `internal/analysis/techdebt.go`
- `internal/analysis/timeline.go`
- `internal/mcp/executor/dispatch/analyzer.go`
- `internal/mcp/executor/dispatch/dispatch.go`
- `internal/mcp/executor/dispatch/params.go`
- `internal/mcp/response/serialize/output_manager.go`
- `internal/params/params.go`
- `internal/params/params_test.go`
- `tasks/gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params.md`