---
id: gap-routine-architecture-analysis-dup-agy-fixture-reader
title: "architecture-analysis: Byte-identical 10-statement fixture reader (75
  normalized tokens) re-implemented in two test packages; only the
  fixture-directory constant differs, and both "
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
Byte-identical 10-statement fixture reader (75 normalized tokens) re-implemented in two test packages; only the fixture-directory constant differs, and both fail identically on read error and empty fixture.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1797265711254` · ts `2026-12-14T16:28:31.254Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- concept_key：`architecture-analysis|dup-agy-fixture-reader`
- 观测符号：`readAgyFixture`、`readAgyMCPFixture`
- 涉及文件：
- `internal/provider/agy/fixture_test.go:24`
- `cmd/mcp-server/agy_integration_test.go:74`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move one parameterized copy (dir, name) into internal/testutil and call it from both test packages; AC both agy fixture suites pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `architecture-analysis|dup-agy-fixture-reader` 不再以同一 concept_key 复发（同 routine + concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-14T16:28:31.254Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-agy-fixture-reader`（routine `architecture-analysis`，runId `architecture-analysis-1797265711254`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
- 处置结论：**修掉**。新增唯一共享读取器 `internal/testutil.ReadNonEmptyFixture(t testing.TB, dir, name string)`（读失败或空白即 `t.Fatalf`，与两份原实现逐字同语义）。
- `internal/provider/agy/fixture_test.go` 的 `readAgyFixture` 与 `cmd/mcp-server/agy_integration_test.go` 的 `readAgyMCPFixture` 函数体已删除；两包改为直接调用共享实现，仅保留各自的 fixture 目录常量（`fixtureDir` / `agyMCPFixtureDir`）。
- 实跑（worktree `meta-cc-worktrees/gap-routine-architecture-analysis-dup-agy-fixture-reader`，commit `6cd64bc`）：
  - `go test ./internal/testutil/ ./internal/provider/agy/` → `ok` / `ok`
  - `go test ./cmd/mcp-server/ -run 'TestAgyMCP' -v` → 4/4 PASS
- `gofmt -l` 对三个改动文件无输出；`go vet ./internal/testutil/ ./internal/provider/agy/ ./cmd/mcp-server/` exit 0。

## Dark axis (ADR-007)
- L_D code:doc line-delta reading (develop..HEAD, git numstat): codeLines=58 docLines=0 ratio=0.000 verdict=not-flagged

## Touches
- `internal/provider/agy/fixture_test.go`
- `cmd/mcp-server/agy_integration_test.go`
- `internal/testutil/fixtures.go`
- `tasks/gap-routine-architecture-analysis-dup-agy-fixture-reader.md`