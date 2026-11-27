---
id: gap-routine-architecture-analysis-dup-provider-dispatch-and-validation
title: 'architecture-analysis: Three sites re-implement the same
  claude/codex/all switch and emit the identical error `invalid provider %q:
  must be "claude", "codex", or "all"`; adding a f'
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
Three sites re-implement the same claude/codex/all switch and emit the identical error `invalid provider %q: must be "claude", "codex", or "all"`; adding a fourth provider requires editing all three or they diverge, and the two discovery switches are exact structural clones (59 normalized tokens, confirmed by go/ast clone scan).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795738990150` · ts `2026-11-27T00:23:10.150Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildDirectoryResult`、`BuildMetadataResult`、`ParseProviderFilter`
- 涉及文件：
- `internal/mcp/query/discovery/discovery.go:38`
- `internal/mcp/query/discovery/discovery.go:311`
- `internal/provider/rawfiles/rawfiles.go:53`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract one shared provider-name resolver (name -> provider set + canonical invalid-provider error) and have the three call sites delegate, keeping only the per-provider body work distinct.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-27T00:23:10.150Z

## Evidence
- 复核：`.quay/routine-findings.jsonl` 第 144 行即该 finding（routine `architecture-analysis`、runId `architecture-analysis-1795738990150`、findingId `dup-provider-dispatch-and-validation`、verdict `confirmed`）。探针快照里的三处 switch 中，两处（`BuildDirectoryResult`、`BuildMetadataResult`）已由前序 sibling 任务 `gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch`（commit 537b0d5，已是 develop 祖先）折叠进 `discovery/providerdispatch.Dispatch`；剩下的 `rawfiles.ParseProviderFilter` 仍内联 claude/codex/all switch 与同一份错误文案 —— 即「加第四个 provider 仍要改多处、错误文案仍有两份」的重复在实现前确实还在。
- 处置（修掉）：新增叶子包 `internal/provider/selection` —— `Normalize`/`IsAll`/`Resolve`/`InvalidError`/`Names` 是唯一的 provider 名解析器（名字 -> provider 集合 + 规范 invalid-provider 错误）。`providerdispatch.Dispatch` 与 `rawfiles.ParseProviderFilter` 都改为委托它；每个 provider 的结果整形（buildClaude*/buildCodex*）仍留在各自工具内。
- 读数（本分支 vs develop 52c808a）：非测试代码里的 `switch providerName` 1 → 0；`invalid provider %q` 硬编码文案 2 → 1（仅剩 `selection.go` 的规范实现）；委托点 `selection.Resolve`/`Normalize`/`IsAll`/`InvalidError` 0 → 4。
- `go test -count=1 ./internal/provider/selection/... ./internal/provider/rawfiles/... ./internal/mcp/query/discovery/...`：全部 ok。
- `go test -count=1 ./internal/analysis/... ./internal/mcp/executor/... ./internal/mcp/pipeline/...`：全部 ok；`go vet` 上述包：clean（`go build ./...` 亦通过）。
- 回归闸：`TestProviderNameResolutionIsShared`（rawfiles 包）与 `TestProviderNameResolutionIsShared`（providerdispatch 包）在任一调用点重新内联 provider switch 或错误文案时失败；`provider/selection` 表驱动测试钉住完整映射、host default、声明顺序、`all` 返回副本、精确错误文案。
- 本任务需跑产出者/修复的部分由派发链（本 worker）执行，例程只立案未代跑。
该轴仍暗,理由:本次只做 provider 名解析去重，未产生分层/目标轴的数值读数

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-provider-dispatch-and-validation`（routine `architecture-analysis`，runId `architecture-analysis-1795738990150`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/query/discovery/providerdispatch/providerdispatch.go`
- `internal/mcp/query/discovery/providerdispatch/provider_resolver_shared_test.go` (new)
- `internal/provider/rawfiles/rawfiles.go`
- `internal/provider/rawfiles/provider_resolver_shared_test.go` (new)
- `internal/provider/selection/selection.go` (new)
- `internal/provider/selection/selection_test.go` (new)
- `tasks/gap-routine-architecture-analysis-dup-provider-dispatch-and-validation.md`