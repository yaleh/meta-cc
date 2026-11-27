---
id: gap-routine-architecture-analysis-arch-dup-query-expression-filter
title: "architecture-analysis: applyExpressionFilter (tools.go:63-80) and
  AnalyzeTimeSeries (stats_helpers.go:28-45) contain the same 18-line
  record-map{f tool,status,uuid,error}+expr.Eval"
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
applyExpressionFilter (tools.go:63-80) and AnalyzeTimeSeries (stats_helpers.go:28-45) contain the same 18-line record-map{f tool,status,uuid,error}+expr.Evaluate loop, and stats already imports resources for ErrFilterInvalid, so no import constraint justifies the copy.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794418221808` · ts `2026-11-11T17:30:21.808Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`applyExpressionFilter`、`AnalyzeTimeSeries`
- 涉及文件：
- `internal/query/resources/tools.go:53`
- `internal/query/stats/stats_helpers.go:19`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Export one FilterToolCalls(toolCalls, expression) helper in resources and have AnalyzeTimeSeries call it; AC: a single Evaluate loop exists repo-wide and go test ./internal/query/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-11T17:30:21.808Z

## 验证记录
- 复核（2026-11-27）：finding 为真。改动前 `internal/query/resources/tools.go` 的 `applyExpressionFilter` 与 `internal/query/stats/stats_helpers.go` 的 `AnalyzeTimeSeries` 各自内联同一段「record map{tool,status,uuid,error} → `expr.Evaluate`」循环；stats 已 import `resources`（ErrFilterInvalid），无 import 约束。
- 处置：**已修掉**。`resources.applyExpressionFilter` 导出为 `resources.FilterToolCalls(toolCalls, expression)`（`internal/query/resources/tools.go:53`）；`stats.AnalyzeTimeSeries` 改为直接调用它（`internal/query/stats/stats_helpers.go:19`），删除 stats 侧重复的 ParseExpression/Evaluate 循环以及随之不再使用的 `fmt`、`filter` import。
- 单一实现核验：`grep -rn "expr.Evaluate\|ParseExpression" --include=*.go internal/query/ | grep -v _test.go` → 仅命中 `internal/query/resources/tools.go:61`（ParseExpression）与 `internal/query/resources/tools.go:75`（Evaluate），repo-wide 只剩一处 Evaluate 循环。
- 行为等价：空表达式仍原样返回输入；invalid 表达式仍以 `ErrFilterInvalid` 包装返回（stats 侧直接透传 resources 的包装错误，`errors.Is` 保持成立）；新增 `TestFilterToolCalls` 覆盖 filter / 空表达式 / invalid 三种情形。
- 实跑：`gofmt -l`（无输出）、`go build ./...`（exit 0）、`go test ./internal/query/...`（9 个包全部 ok）。
- 提交：`24307b5 refactor(query): export FilterToolCalls and reuse it in AnalyzeTimeSeries`（3 files changed, 25 insertions(+), 34 deletions(-)）。
- L_D duplication: eval_loops_after=1 record_map_sites=1 codeAdded=25 codeDeleted=34 window=develop...HEAD（源码 tools.go + stats_helpers.go + 测试，不含任务记录文件）

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-dup-query-expression-filter`（routine `architecture-analysis`，runId `architecture-analysis-1794418221808`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/resources/tools.go`
- `internal/query/resources/tools_internal_test.go`
- `internal/query/stats/stats_helpers.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-query-expression-filter.md`