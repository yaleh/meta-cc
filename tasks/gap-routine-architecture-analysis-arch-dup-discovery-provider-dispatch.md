---
id: gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch
title: "architecture-analysis: BuildDirectoryResult/BuildMetadataResult are an
  exact structural clone (10 normalized statements, 43 tokens, identical
  provider switch) and buildAllDirectory"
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
BuildDirectoryResult/BuildMetadataResult are an exact structural clone (10 normalized statements, 43 tokens, identical provider switch) and buildAllDirectoryResult/buildAllMetadataResult are 0.821-similar 19-line clones, so every provider-dispatch change lands twice.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794245388971` · ts `2026-11-09T17:29:48.971Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildDirectoryResult`、`BuildMetadataResult`、`buildAllDirectoryResult`、`buildAllMetadataResult`
- 涉及文件：
- `internal/mcp/query/discovery/discovery.go:38`
- `internal/mcp/query/discovery/discovery.go:311`
- `internal/mcp/query/discovery/discovery.go:159`
- `internal/mcp/query/discovery/discovery.go:453`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Collapse to one provider dispatcher plus one generic all-provider fan-out helper; AC: one switch and one fan-out body, go test ./internal/mcp/query/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-09T17:29:48.971Z

## Evidence
- 复核：`.quay/routine-findings.jsonl` 第 118 行即该 finding（routine `architecture-analysis`、runId `architecture-analysis-1794245388971`、findingId `arch-dup-discovery-provider-dispatch`、verdict `confirmed`）。finding 里的 `discovery.go:38/159/311/453` 是 discovery 拆包前单文件的旧行号；当前载体为 `internal/mcp/query/discovery/discovery.go` 与 `internal/mcp/query/discovery/metadata/metadata.go`，重复本身在实现前仍然存在（两份 `switch providerName` + 两份 `buildAll*Result` 汇总循环）。
- 处置：新增叶子包 `internal/mcp/query/discovery/providerdispatch` —— `Dispatch` 是唯一的 provider 选择点（含 `all` 分支与既有精确报错文案），`FanOut` 是唯一一份全 provider 汇总体（逐 provider 结果 + 失败告警 + 「无任何 provider 有数据」才失败 + 可选 extra 字段）。`BuildDirectoryResult` / `BuildMetadataResult` 都改为调用它，两份旧 switch 与两份旧 fan-out 已删除。
- 读数（基线 `develop` 2d958f4 vs 本分支）：两文件内 `switch providerName` 2 → 0；`func buildAll*` 2 → 0；共享入口 `providerdispatch.Dispatch` 0 → 2 处调用、`FanOut` 1 份实现。
- `go test -count=1 ./internal/mcp/query/...`：全部 ok（query / discovery / discovery/metadata / discovery/paths / discovery/providerdispatch / discovery/schema / discovery/templates；engine、stage 无测试文件）。
- 回归闸：`TestProviderDispatchIsShared`（discovery 包）在任一工具重新内联 provider switch 或不再走 `providerdispatch.Dispatch` 时失败；`providerdispatch` 表驱动测试钉住 provider 选择、精确 invalid-provider 文案、`all` 的固定顺序/告警/null warnings 形状/全失败报错/extra 合并。
- 本任务需跑产出者/修复的部分由派发链（本 worker）执行，例程只立案未代跑。
该轴仍暗,理由:本次只做 provider 分发调用点去重，未产生分层/目标轴的数值读数

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-dup-discovery-provider-dispatch`（routine `architecture-analysis`，runId `architecture-analysis-1794245388971`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/query/discovery/metadata/metadata.go`
- `internal/mcp/query/discovery/providerdispatch/providerdispatch.go` (new)
- `internal/mcp/query/discovery/providerdispatch/providerdispatch_test.go` (new)
- `internal/mcp/query/discovery/provider_dispatch_shared_test.go` (new)
- `tasks/gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch.md`