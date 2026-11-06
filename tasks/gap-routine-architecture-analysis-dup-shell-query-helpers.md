---
id: gap-routine-architecture-analysis-dup-shell-query-helpers
title: "architecture-analysis: 392 lines of tracked jq-based query filtering
  live under a Go internal package with no Go files and zero references from any
  .go file, Makefile, or CI script"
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
392 lines of tracked jq-based query filtering live under a Go internal package with no Go files and zero references from any .go file, Makefile, or CI script, duplicating the jq execution now owned by internal/query/engine (jq.go/stage2.go) and internal/mcp/query/engine (query.go); they also diverge because the shell path filters raw JSONL lines while the Go engines normalize records first.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793986120879` · ts `2026-11-06T17:28:40.879Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`usage`
- 涉及文件：
- `internal/query/shell_helpers/query_helper.sh:1`
- `internal/query/shell_helpers/query_tool_errors.sh:1`
- `internal/query/shell_helpers/query_user_messages.sh:1`
- `docs/architecture/metadata-driven-query-architecture.md:80`
- kind：`duplication`
- verdict：`duplicate-implementation`

## Requested action
Delete internal/query/shell_helpers/ (or move it to scripts/legacy/) and drop the three bullets at docs/architecture/metadata-driven-query-architecture.md:80-82; AC: no Go/Makefile reference to shell_helpers remains and go build ./... plus make test are green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-06T17:28:40.879Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-shell-query-helpers`（routine `architecture-analysis`，runId `architecture-analysis-1793986120879`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
- 复核：`git grep -nF -e shell_helpers -e query_helper.sh -e query_user_messages.sh -e query_tool_errors.sh` 在代码/构建/CI 文件中零命中（仅任务记录自身引用）；`internal/query/shell_helpers/` 只有三个 shell 脚本、没有 Go 文件，也没有任何 `.go`/Makefile/CI 调用方，确认与 `internal/query/engine`（jq.go/stage2.go）及 `internal/mcp/query/engine`（query.go）的 jq 执行重复。
- 处置：删除 `internal/query/shell_helpers/` 下三个脚本，并移除设计文档 `docs/architecture/metadata-driven-query-architecture.md` 的 "Shell Helper Tools" 小节（提交 57ce75e：4 files changed, 400 deletions）。
- 验证：`go build ./...` exit 0；`go test ./internal/query/...` 全绿（query、catalog、common、engine、files、resources、signals、stats、stream）。
- L_D duplication: shell_helper_files_before=3 shell_helper_files_after=0 shell_helper_lines_deleted=392 doc_bullets_removed=3 go_build_exit=0 window=develop...HEAD（源码提交，不含 task_write 追加的任务记录文件）

## Touches
- `internal/query/shell_helpers/query_helper.sh`
- `internal/query/shell_helpers/query_tool_errors.sh`
- `internal/query/shell_helpers/query_user_messages.sh`
- `docs/architecture/metadata-driven-query-architecture.md`
- `tasks/gap-routine-architecture-analysis-dup-shell-query-helpers.md`