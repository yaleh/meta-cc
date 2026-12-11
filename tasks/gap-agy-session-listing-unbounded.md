---
id: gap-agy-session-listing-unbounded
title: "agy: 会话列举无有界分页（对比 Codex ListSessionsPage/FetchSessionsBounded）"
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
Codex 有 `ListSessionsPage`（`internal/provider/codex/provider.go:230`）与 `FetchSessionsBounded`（`:297`），`internal/mcp/executor/querysessions/sessions.go:141` 在 `providerName=="codex" && limit>0 && scope!="session" && filter.SessionID==""` 时走有界路径。agy 分支（`sessions.go:161-190`）始终调用 `ListSessionsFiltered` 全量枚举（`internal/provider/agy/provider.go:99`），没有 cursor/limit 下推；本机 `conversation_summaries` 436 行、本项目 12 行，当前规模可接受，但无有界保证。

## Proposal
为 agy 实现有界列举：`ListSessionsPage(ctx, filter, cursor)`（summaries DB 以 `last_modified_time DESC, conversation_id ASC` 的 keyset/offset 分页）与 `FetchSessionsBounded`，并在 `querysessions` 的 codex 同条件分支中接入 agy；保持跨 provider 合并的确定性排序与 offset 语义。

## Plan
1. 在 agy provider 增加分页查询（只查 summaries 元数据，不读 transcript）。
2. 定义 cursor 编码/校验；非法 cursor 返回可诊断错误。
3. 接入 `querysessions` 的有界分支；覆盖 `session` scope 与 `session_id` 的例外（走全量/精确路径）。
4. 测试：分页边界、空页、稳定排序、与全量结果一致。

## Acceptance Criteria
- [ ] agy 支持有界分页，`limit` 不再需要全量枚举。
- [ ] 分页结果与全量排序一致；非法 cursor 明确报错。
- [ ] `querysessions` 对 agy 走有界路径并与 Codex 语义对齐。
- [ ] 测试覆盖分页边界与空结果。

## Definition of Done
- [ ] 大规模 agy store 下查询有界、可预测。
- [ ] 测试在干净 checkout 可重复。

## Touches
- tasks/gap-agy-session-listing-unbounded.md
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/mcp/executor/querysessions/sessions.go
- internal/mcp/executor/querysessions/sessions_test.go