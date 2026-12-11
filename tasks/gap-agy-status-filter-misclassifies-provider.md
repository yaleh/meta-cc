---
id: gap-agy-status-filter-misclassifies-provider
title: "agy: status/archived 过滤报错文案把 agy 误归入不携带该元数据"
status: ready
labels:
  - gap
  - agy
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - gap-agy-summaries-metadata-columns-unread
goal_ac: AC-001
---
## Finding
实测 `query_sessions {provider:"agy", status:"active"}` 返回错误：`filter "status" is only supported for provider="codex" or provider="all" (Claude sessions don't carry this metadata)`。该文案把 agy 与 Claude 一起归入“不携带该元数据”，但 agy 的 `conversation_summaries.status` 全库 436 行均有值（`CASCADE_RUN_STATUS_IDLE`），`conversations_fts.archived` 653 行均有值（0）。因此文案不准确，且能力本可实现。

## Proposal
在任务 `gap-agy-summaries-metadata-columns-unread` 完成 status/archived 映射后，为 agy 实现 `status`/`archived` 过滤；若暂不实现，则把错误文案改为按 provider 能力矩阵精确描述（明确指出 agy 可携带但尚未接线），并加测试防止文案再次误归。

## Plan
1. 在 `querysessions/filter.go` 的 provider 能力判断中加入 agy。
2. 若实现：把 filter 传到 agy provider 的 summaries 查询（SQL WHERE status/archived）。
3. 若仅修文案：从 `selection.Names()` 派生支持列表，避免硬编码。
4. 测试：agy status/archived 过滤的返回集与非零断言；错误文案对不支持 provider 的断言。

## Acceptance Criteria
- [x] `query_sessions {provider:"agy", status:"active"}` 不再返回把 agy 误归入 Claude 的错误文案。
- [x] 若实现过滤：返回集与 summaries 中的 status 一致，并有非零断言。
- [x] 测试覆盖 agy 与至少一个不支持 provider 的分支。
- [x] 文档说明 agy 的 status 语义。

## Definition of Done
- [x] 过滤能力与错误文案一致，不再误导调用方模型。
- [x] 测试在干净 checkout 可重复。

## Touches
- tasks/gap-agy-status-filter-misclassifies-provider.md
- internal/mcp/executor/querysessions/filter.go
- internal/mcp/executor/querysessions/sessions.go
- internal/mcp/executor/querysessions/filter_test.go
- internal/provider/agy/provider.go
- docs/reference/agy-history-model.md

## 验证记录
- `go test -count=1 ./internal/mcp/executor/querysessions/...` → ok：新增 `TestHandleQuerySessions_Agy_StatusFilterMatchesSummaries`（非零断言 2 条 agy 会话，status 由 summaries 的 `CASCADE_RUN_STATUS_IDLE` 映射为 `active`，archived=false；archived=true 为空集且不报错）与 `TestHandleQuerySessions_UnsupportedFilterErrorNamesRequestedProvider`（agy 与 claude 两个不支持 provider 分支，错误文案各自具名）。
- `go build ./...` → BUILD_OK；`go vet ./internal/mcp/executor/querysessions/...` → VET_OK。
- agy status/archived 的字段映射与文档已在 develop 的 76a01a0（`gap-agy-summaries-metadata-columns-unread`）落地；本任务补齐 query_sessions 边界上缺失的回归断言，使能力与文案保持一致。
- 该轴仍暗,理由:本任务只新增 querysessions 回归测试并核验既有 agy 元数据映射，未新增生产模块依赖边，L_D/L_G 没有本任务可测的新读数。