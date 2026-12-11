---
id: gap-agy-summaries-metadata-columns-unread
title: "agy: readSummaries 只读 4 列，status/parent/nesting/agent/source 未映射且
  CreatedAt=UpdatedAt"
status: ready
labels:
  - gap
  - agy
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - gap-agy-token-usage-and-model-never-parsed
goal_ac: AC-001
---
## Finding
`internal/provider/agy/provider.go:331` 的 `readSummaries` 只 SELECT `conversation_id,title,workspace_uris,last_modified_time`；`sessionFromRow`（`:388-397`）令 `CreatedAt=UpdatedAt=last_modified_time`。实测 `PRAGMA table_info(conversation_summaries)` 还有 `status,source,agent_name,parent_conversation_id,nesting_depth,step_count,last_user_input_time,project_id,killed` 等列：全库 436 行 `status=CASCADE_RUN_STATUS_IDLE`，`last_user_input_time` 有值（如 `8ecd061d-…` last_modified=09:02:30、last_user_input=09:00:37），`parent_conversation_id`/`agent_name` 当前为空。实测 `query_sessions {provider:"agy"}` 返回 `title=""`、`model=""`、`status=""`；Codex 同查询返回 `model="openai"`、`status="active"`。因此 agy 的会话元数据能力明显低于 Codex。

## Proposal
把 summaries 中已存在、且契约允许的列映射到 `conversation.Session`：`Status/Archived`（定义 `CASCADE_RUN_STATUS_IDLE` 的语义映射）、`ParentThreadID/Lineage/IsSubagent`（parent_conversation_id/nesting_depth）、`SourceKind`（source）、`CreatedAt`（last_user_input_time 或首个 step 时间），并在可用时补 `Model`。未观测/空列保持零值，不猜测。

## Plan
1. 扩展 summaries 投影列与 `sessionFromRow`，明确每个字段的来源与零值语义。
2. 为 status 枚举建立显式映射表（未知值保留原值或归为 unknown，不静默当 active）。
3. 更新 `provider_test.go`：真实列值、CreatedAt≠UpdatedAt、parent/nesting 映射、空值不伪造。
4. 更新 `docs/reference/agy-history-model.md` 的 Session 字段表。

## Acceptance Criteria
- [ ] `query_sessions {provider:"agy"}` 返回的 `status`、`created_at`、`updated_at` 不再恒为空/相等；有 parent/nesting 数据时正确映射。
- [ ] 未知 status 值不被静默当作 active；空列保持零值。
- [ ] 单测覆盖真实列值、CreatedAt≠UpdatedAt、parent/nesting、未知枚举。
- [ ] 文档字段表与实际映射一致。

## Definition of Done
- [ ] 元数据能力与 Codex 的字段语义对齐（可查询、可过滤）。
- [ ] 测试在干净 checkout 可重复。

## Touches
- tasks/gap-agy-summaries-metadata-columns-unread.md
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/mcp/executor/querysessions/entry.go
- docs/reference/agy-history-model.md