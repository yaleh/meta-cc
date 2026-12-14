---
id: gap-routine-architecture-analysis-dup-analysis-tool-exec-test-harness
title: "architecture-analysis: Normalized go/ast body hash is identical for all
  three (185 tokens, 17 statements): the same test.jsonl abs-path/stat setup,
  setupAnalysisTestProjectDir, ana"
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
Normalized go/ast body hash is identical for all three (185 tokens, 17 statements): the same test.jsonl abs-path/stat setup, setupAnalysisTestProjectDir, analysis.New() call and JSON unmarshal prologue is copy-pasted three times.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1797265711254` · ts `2026-12-14T16:28:31.254Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- concept_key：`architecture-analysis|dup-analysis-tool-exec-test-harness`
- 观测符号：`TestAnalyzeBugsToolExecution`、`TestGetWorkPatternsToolExecution`、`TestGetTimelineToolExecution`
- 涉及文件：
- `cmd/mcp-server/analysis_bugs_test.go:27`
- `cmd/mcp-server/analysis_patterns_test.go:25`
- `cmd/mcp-server/analysis_timeline_test.go:61`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract a runAnalysisTool(t, toolArgs map[string]interface{}) map[string]interface{} helper in cmd/mcp-server and keep only the per-tool field assertions inline; AC all three tests still pass.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `architecture-analysis|dup-analysis-tool-exec-test-harness` 不再以同一 concept_key 复发（同 routine + concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-14T16:28:31.254Z

## 处置结论

已修（不是「已注意到」）：在 `cmd/mcp-server/analysis_bugs_test.go` 新增 `runAnalysisTool(t, toolArgs, invoke)`，收敛 test.jsonl 的 abs-path/stat、`setupAnalysisTestProjectDir`、`analysis.New()` 调用与 JSON 反序列化 prologue；三个执行测试（外加共享同一 prologue 的 `TestGetTimelineStatsOnly`）只保留各自字段断言。requested action 的两参签名不带工具身份，故额外以 `invoke func(map[string]interface{}) (string, error)` 回调传入具体工具调用，其余形态按要求。实跑 `go test ./cmd/mcp-server/... -count=1` → `ok github.com/yaleh/meta-cc/cmd/mcp-server 1.532s`；四个目标测试 `-run` 逐项 PASS。

- L_D duplication: duplicate_preludes_before=4 duplicate_preludes_after=1 shared_helper_sites=4 code_added=30 code_deleted=73 window=develop..HEAD

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-analysis-tool-exec-test-harness`（routine `architecture-analysis`，runId `architecture-analysis-1797265711254`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `cmd/mcp-server/analysis_bugs_test.go`
- `cmd/mcp-server/analysis_patterns_test.go`
- `cmd/mcp-server/analysis_timeline_test.go`
- `tasks/gap-routine-architecture-analysis-dup-analysis-tool-exec-test-harness.md`