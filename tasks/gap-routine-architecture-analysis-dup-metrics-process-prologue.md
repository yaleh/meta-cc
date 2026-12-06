---
id: gap-routine-architecture-analysis-dup-metrics-process-prologue
title: "architecture-analysis: Both are 10-statement clones (0.966
  normalized-token similarity): pid→process.NewProcess→slog.Debug on
  error→return -1 differs only in the gopsutil accessor "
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
Both are 10-statement clones (0.966 normalized-token similarity): pid→process.NewProcess→slog.Debug on error→return -1 differs only in the gopsutil accessor and log text, and process.NewProcess is constructed twice in one file.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796516777913` · ts `2026-12-06T00:26:17.913Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`GetCPUUtilization`、`GetFileDescriptorCount`
- 涉及文件：
- `internal/mcp/metrics/metrics.go:233`
- `internal/mcp/metrics/metrics.go:256`
- kind：`duplication`
- verdict：`duplicate`

## Requested action
Extract currentProcess() (or generic withProcess) owning the -1-on-error policy; AC: one process.NewProcess call site in metrics.go, both getters delegate, and go test ./internal/mcp/metrics/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-06T00:26:17.913Z

## 处置结论
- 修复（不是「已注意到」）：抽出泛型助手 `withProcess[T]`，由它独占持有 `pid -> process.NewProcess -> slog.Debug -> 回退哨兵` 的前置逻辑；`GetCPUUtilization` 与 `GetFileDescriptorCount` 都委托给它，两处 10 语句克隆合并为一处。
- 结构读数：`grep -c 'process.NewProcess' internal/mcp/metrics/metrics.go` = 1（修复前 2）。
- 行为契约不变：两个 getter 仍返回真实读数，失败时回退到 `-1`（CPU 为 `-1.0`）。
- 机械守卫：新增 `TestProcessLookupHasSingleCallSite`，用 `go/ast` 断言 `process.NewProcess` 仅 1 个调用点且两个 getter 均调用 `withProcess`。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-metrics-process-prologue`（routine `architecture-analysis`，runId `architecture-analysis-1796516777913`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 验证记录
- 命令：`go test ./internal/mcp/metrics/... -v`
- 结果：PASS —— `TestResourceGettersRespectSentinelContract` 与 `TestProcessLookupHasSingleCallSite` 均通过（`ok github.com/yaleh/meta-cc/internal/mcp/metrics 0.007s`）。
- `go build ./...`：exit 0；`go vet ./internal/mcp/metrics/`：通过；`gofmt -l internal/mcp/metrics/`：无输出。
- 调用点：`grep -n 'process.NewProcess' internal/mcp/metrics/metrics.go` 仅命中 `metrics.go:240` 一处。

## ADR-007 暗轴记录
- L_D metrics-process-prologue: process.NewProcess call-sites=1 (was 2)

## Touches
- `internal/mcp/metrics/metrics.go`
- `internal/mcp/metrics/metrics_test.go`
- `tasks/gap-routine-architecture-analysis-dup-metrics-process-prologue.md`