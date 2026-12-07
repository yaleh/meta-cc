---
id: gap-routine-architecture-analysis-dup-query-engine-runquery-timerange
title: "architecture-analysis: 0.988 normalized-token similarity over 85/87
  tokens and 6 statements each; the bodies differ only in StreamFiles vs
  StreamFilesWithTimeRange while both repea"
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
0.988 normalized-token similarity over 85/87 tokens and 6 statements each; the bodies differ only in StreamFiles vs StreamFilesWithTimeRange while both repeat BuildExpression, CompileExpression and the transform-all-null warning (whose literal is also duplicated at internal/query/engine/stage2.go:115).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796603188289` · ts `2026-12-07T00:26:28.289Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`RunQuery`、`RunQueryWithTimeRange`
- 涉及文件：
- `internal/mcp/query/engine/query.go:266`
- `internal/mcp/query/engine/query.go:280`
- kind：`duplication`
- verdict：`duplicate`

## Requested action
Fold both bodies into a private runQueryCore(ctx, files, filter, transform, limit, tr *ParsedTimeRange) and delegate from the two JQRunner methods; AC: exactly one BuildExpression/CompileExpression/transformAllNullWarning block in query.go, a table test proves both exported paths emit the warning, go test ./internal/mcp/query/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-07T00:26:28.289Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-query-engine-runquery-timerange`（routine `architecture-analysis`，runId `architecture-analysis-1796603188289`）所描述的问题被复核并处置
  - 复核：`RunQuery`（原 query.go:266）与 `RunQueryWithTimeRange`（原 query.go:280）的函数体除 `StreamFiles` vs `StreamFilesWithTimeRange` 外逐句相同，各含一份 BuildExpression / CompileExpression / transformAllNullWarning 块。
  - 处置：抽出私有 `runQueryCore(ctx, files, filter, transform, limit, tr *ParsedTimeRange)`，内部统一调用 `e.streamFiles(..., tr)`；两个 JQRunner 方法只以 `nil` / `&tr` 委派。提交 `35ff3ec`。
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案
  - 已修掉。复核命令与读数：`grep -n 'e.BuildExpression\|e.CompileExpression\|transformAllNullWarning' internal/mcp/query/engine/query.go` 只命中 3 行 —— 1 处 `e.BuildExpression`（runQueryCore）、1 处 `e.CompileExpression`（runQueryCore）、1 处 `transformAllNullWarning` 追加（另加 1 处 const 定义）。
  - 表驱动测试 `TestRunQueryCore_TransformAllNullWarning_BothPaths`（internal/mcp/query/query_transform_warning_test.go）覆盖 `RunQuery` 与 `RunQueryWithTimeRange` × {all-null transform, valid transform} 四个子用例，all-null 两例要求发出 warning、valid 两例要求不发出，全 PASS。
  - `go test ./internal/mcp/query/...` 全部包 ok。

## DoD
- [x] 上面的判据实跑通过
  - `go test ./internal/mcp/query/...` → ok（internal/mcp/query 及其 discovery/* 子包，engine/stage 无测试文件）；新增表测试 4/4 子用例 PASS。
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑
  - 修复由 worker 派发链的 per-task worker 在本任务 worktree（task/gap-routine-architecture-analysis-dup-query-engine-runquery-timerange）内执行并提交，例程未代跑。

## Touches
- `internal/mcp/query/engine/query.go`
- `internal/mcp/query/query_transform_warning_test.go`
- `tasks/gap-routine-architecture-analysis-dup-query-engine-runquery-timerange.md`

## ADR-007 暗轴记录
- 该轴仍暗,理由：本工作区未声明 design_evolution_readings 子系统，L_D/L_G 无可用测量面；本次是单文件重复代码收敛，证据以 grep 计数与 go test 为准。
