---
id: gap-routine-architecture-analysis-orphan-query-builder-subpackages
title: "architecture-analysis: 615 non-test LOC across three builder packages
  with zero non-test importers: the go list import graph shows nothing outside
  them imports internal/query/{cont"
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
615 non-test LOC across three builder packages with zero non-test importers: the go list import graph shows nothing outside them imports internal/query/{context,projectstate,prompts}, and the internal/query facade (reexport.go) re-exports only resources+signals, so they are reachable only from their own tests since d54b127.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793899680741` · ts `2026-11-05T17:28:00.741Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildContextQuery`、`BuildProjectState`、`BuildSuccessfulPrompts`
- 涉及文件：
- `internal/query/context/context.go:52`
- `internal/query/projectstate/project_state.go:38`
- `internal/query/prompts/prompts.go:44`
- kind：`structural-drift`
- verdict：`confirmed`

## Requested action
Delete the three packages (or re-export and wire them to a real consumer); AC: `go list ./... | grep -E 'internal/query/(context|projectstate|prompts)$'` is empty, or each package has >=1 non-test importer, and `go test ./...` passes.

## 复核与处置
- 复核结论（2026-11-06，在 task worktree 上实跑）：finding 成立。`go list ./... | grep -E 'internal/query/(context|projectstate|prompts)$'` 列出三个包；`grep -rn` 显示除这三个包自身及其测试外，没有任何 Go 文件导入它们；`internal/query/reexport.go` 只 re-export `resources` + `signals`。对应 MCP 工具 `query_context` / `query_project_state` / `query_successful_prompts` 已在 phase-25 cleanup 中移除（`internal/release/doc_contract_test.go` 的 §Removed Tools 把它们映射到 two-stage workflow），因此这些 builder 已无生产消费者。
- 处置：删除 `internal/query/{context,projectstate,prompts}` 的 6 个文件（615 非测试 LOC + 测试，共 910 行），并从 `internal/query/reexport.go` 的包注释中移除这三个包名。未选择「re-export 并接线」：那会为一个已经删除的 MCP 工具面复活死 API。
- 验证（worktree 全量实跑）：`go list ./... | grep -E 'internal/query/(context|projectstate|prompts)$'` 输出为空（grep exit 1）；`go build ./...` 通过；`go test ./...` 通过（exit 0）。
- L_D diff: docLines=0 codeLines=918 ratio=0.000 verdict=PASS（`phase-declare --ld-reading` 对 `git diff --numstat develop...HEAD` 的读数）

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-05T17:28:00.741Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `orphan-query-builder-subpackages`（routine `architecture-analysis`，runId `architecture-analysis-1793899680741`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/query/context/context.go`
- `internal/query/context/context_test.go`
- `internal/query/projectstate/project_state.go`
- `internal/query/projectstate/project_state_test.go`
- `internal/query/prompts/prompts.go`
- `internal/query/prompts/prompts_test.go`
- `internal/query/reexport.go`
- `tasks/gap-routine-architecture-analysis-orphan-query-builder-subpackages.md`
