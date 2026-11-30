---
id: gap-routine-architecture-analysis-dup-executor-registry-name-helper
title: "architecture-analysis: Two byte-identical 10-line helpers in the same
  package build the union of specialToolRegistry and queryHandlerRegistry under
  different names."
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
Two byte-identical 10-line helpers in the same package build the union of specialToolRegistry and queryHandlerRegistry under different names.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795998266498` · ts `2026-11-30T00:24:26.498Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`dispatchableTools`、`registeredToolNames`
- 涉及文件：
- `internal/mcp/executor/argument_validation_test.go:83`
- `internal/mcp/executor/corpus_tolerance_test.go:278`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Keep one union helper and update the call sites; AC: exactly one definition remains and `go test ./internal/mcp/executor/...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-30T00:24:26.498Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-executor-registry-name-helper`（routine `architecture-analysis`，runId `architecture-analysis-1795998266498`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 验证记录

复核：两处定义确为逐字相同的并集构造——`dispatchableTools`（`argument_validation_test.go`）与 `registeredToolNames`（`corpus_tolerance_test.go`）都把 `specialToolRegistry` + `queryHandlerRegistry` 的键并入同一个 `map[string]bool`，仅函数名不同。

处置（修掉，非「已注意到」）：保留文档更完整的 `dispatchableTools` 作为 executor 包内唯一的并集辅助函数，删除 `registeredToolNames`，把 corpus-tolerance 的两个调用点（`TestCorpusTolerance_EveryRegisteredToolIsClassified`、`TestCorpusTolerance_ClassifierRejectsAnUnclassifiedTool`）改指向 `dispatchableTools`；并在保留函数的注释里写明「单一份并集辅助函数，不要再加第二份同形副本」。

实跑读数（分支 `task/gap-routine-architecture-analysis-dup-executor-registry-name-helper`，提交 `1b03892`）：
- `grep -rn "func dispatchableTools\|func registeredToolNames" --include=*.go .` → 恰好 1 处定义：`internal/mcp/executor/argument_validation_test.go:88:func dispatchableTools() map[string]bool`（`registeredToolNames` 0 处）
- `go test ./internal/mcp/executor/...` → `ok github.com/yaleh/meta-cc/internal/mcp/executor 1.389s`、`ok .../sessiontools 0.005s`，其余子包 `[no test files]`
- `gofmt -l internal/mcp/executor/` → 无输出；`go vet ./internal/mcp/executor/` → 干净

## ADR-007 暗轴
该轴仍暗,理由:本任务只把测试包内一处逐字重复的注册表并集辅助函数收成一份，不改变模块依赖、分层或任何架构数值读数

## Touches
- `internal/mcp/executor/argument_validation_test.go`
- `internal/mcp/executor/corpus_tolerance_test.go`
- `tasks/gap-routine-architecture-analysis-dup-executor-registry-name-helper.md`
