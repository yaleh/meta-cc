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
- [x] `query_sessions {provider:"agy"}` 返回的 `status`、`created_at`、`updated_at` 不再恒为空/相等；有 parent/nesting 数据时正确映射。
- [x] 未知 status 值不被静默当作 active；空列保持零值。
- [x] 单测覆盖真实列值、CreatedAt≠UpdatedAt、parent/nesting、未知枚举。
- [x] 文档字段表与实际映射一致。

## Definition of Done
- [x] 元数据能力与 Codex 的字段语义对齐（可查询、可过滤）。
- [x] 测试在干净 checkout 可重复。

## Touches
- tasks/gap-agy-summaries-metadata-columns-unread.md
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/mcp/executor/querysessions/entry.go
- internal/mcp/executor/querysessions/sessions.go
- docs/reference/agy-history-model.md

## 验证记录
- 单测（worktree `task/gap-agy-summaries-metadata-columns-unread`，2026-12-11）：`go test ./internal/provider/agy/... ./internal/mcp/executor/... ./cmd/mcp-server/...` 全绿。测试用 `t.TempDir()` 自建 store，无宿主状态依赖，可在干净 checkout 复跑。
- 覆盖臂：真实列值映射（status/source/last_user_input_time/parent/nesting）、CreatedAt≠UpdatedAt、未知 status 原样保留而不变 active、空列零值、旧 schema 缺列仍可列出且 Lineage 保持零值。
- 端到端（本 worktree 构建的 `cmd/mcp-server` 走 MCP stdio，配合仓库外临时 agy store）：`query_sessions {provider:"agy", include_subagents:true}` 返回 `status="active"`、`created_at="2026-12-10T09:00:37Z"`、`updated_at="2026-12-10T09:02:30Z"`（不相等）；子会话返回 `parent_thread_id="…0001"`、`lineage="child"`、`is_subagent=true`；未知 status `CASCADE_RUN_STATUS_DRAINING` 原样返回而非 active。
- 过滤端到端：`parent_thread_id` 过滤只返回子会话；`include_subagents=false` 只返回根会话；`status="active"` 返回两行；`source_kind`/`ancestors_of` 对 agy 仍 fail-closed（source 词表按 Codex 枚举校验、ancestors_of 仅 Codex provider）。

## ADR-007 暗轴记录
该轴仍暗,理由:本任务只映射 agy summaries 元数据列与 query_sessions 过滤面，未产生可读的 L_D/L_G 依赖或层级读数。
