---
id: gap-routine-architecture-analysis-arch-god-file-query-discovery
title: "architecture-analysis: discovery.go is the package's only file - 632
  lines (513 non-comment) and 17 funcs - mixing provider dispatch, per-provider
  directory shaping, per-provider m"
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
discovery.go is the package's only file - 632 lines (513 non-comment) and 17 funcs - mixing provider dispatch, per-provider directory shaping, per-provider metadata shaping, JSONL schema/template data and filesystem helpers.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794245388971` · ts `2026-11-09T17:29:48.971Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildDirectoryResult`、`BuildMetadataResult`、`CollectDirectoryMetadata`、`claudeJSONLSchema`、`codexJSONLSchema`、`CountLines`
- 涉及文件：
- `internal/mcp/query/discovery/discovery.go:38`
- `internal/mcp/query/discovery/discovery.go:159`
- `internal/mcp/query/discovery/discovery.go:311`
- `internal/mcp/query/discovery/discovery.go:453`
- `internal/mcp/query/discovery/discovery.go:483`
- `internal/mcp/query/discovery/discovery.go:545`
- `internal/mcp/query/discovery/discovery.go:610`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into directory_result.go, metadata_result.go, schema_docs.go and file_meta.go; AC: no file exceeds 300 non-comment lines and package tests stay green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-09T17:29:48.971Z

## Evidence
- 复核：`.quay/routine-findings.jsonl` 第 120 行即该 finding（routine `architecture-analysis`、runId `architecture-analysis-1794245388971`、findingId `arch-god-file-query-discovery`、verdict `confirmed`、kind `god-file`）。探针行号（discovery.go:38/159/311/453/483/545/610）指向当时的 632 行单文件快照。
- 处置（修掉，且修复早于本任务派发）：develop 上 `internal/mcp/query/discovery/discovery.go` 已由 sibling 重构任务拆分，三个提交都是 develop tip（a82d133）的祖先：
  - `6b4f20b` split schema, templates, paths, metadata into sibling packages —— `discovery/{schema,templates,paths,metadata}`；`claudeJSONLSchema`/`codexJSONLSchema` 移入 `discovery/schema`，`BuildMetadataResult`/`CountLines` 移入 `discovery/metadata` 并由 `discovery` 以薄 re-export 暴露；
  - `537b0d5` share one provider dispatcher and fan-out —— `discovery/providerdispatch` 收拢 provider switch 与 all-provider fan-out；
  - `cd0d280` extract one shared provider-name resolver。
- 读数（代码行 = AST 去掉注释后仍有非空白内容的行；范围 = `internal/mcp/query/discovery/**` 全部 `.go`）：
  - 修复前：`discovery.go` 632 行 / 482 代码行 / 17 funcs / 单文件包（把 `6b4f20b^` 的旧文件喂给同一计数实现复算得到 482）。
  - 修复后：最大文件 `metadata/metadata.go` = 148 代码行 / 202 行；`discovery.go` = 141 代码行 / 216 行；第 3 大 `providerdispatch/providerdispatch_test.go` = 119 代码行。
  - 超过 300 代码行的文件数：0。
- `go test -count=1 ./internal/mcp/query/discovery/...`：6 个包全部 ok（discovery、metadata、paths、providerdispatch、schema、templates）。`go build ./...` 通过。
- 防回归棘轮（本任务新增 `internal/mcp/query/discovery/file_budget_test.go`）：机械钉住「树内任一 `.go` 文件代码行 ≤ 300」与「生产函数 ≤ 100 行」，并有 `TestCountCodeLinesPositiveControl` 防止计数器塌成 0 造成假绿；任一文件重新长成 god-file 即失败，同 finding 不再复发。当前树最大函数 70 行，余量充足。
- 与 finding 建议的偏差（如实记录）：落地形态是 sibling packages（`discovery/{metadata,paths,providerdispatch,schema,templates}`）而不是 finding 建议的同包四文件（directory_result.go / metadata_result.go / schema_docs.go / file_meta.go）。finding 自身的可核判据「无文件超过 300 non-comment 行 + 包测试保持绿」两种形态等价成立；已按前者落地的不再重复搬文件。
- 备注：同 routine 的 2026-11-27 轮（runId `architecture-analysis-1795738990150`）另立了 `god-package-discovery-multiresponsibility`，其正文描述的是修复前的 632 行快照（该轮 finding 的 rationale 与 2026-11-09 完全相同），按 develop 现状已过期，属重复立案；不属本任务范围，仅记录既存机制（routine file-gate）的复发形态。
- 本任务需跑修复/验证的部分由派发链（本 worker）执行，例程只立案未代跑。
- L_G discovery: max_code_lines=148

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-query-discovery`（routine `architecture-analysis`，runId `architecture-analysis-1794245388971`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/query/discovery/file_budget_test.go` (new)
- `tasks/gap-routine-architecture-analysis-arch-god-file-query-discovery.md`