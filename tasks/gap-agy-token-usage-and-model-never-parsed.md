---
id: gap-agy-token-usage-and-model-never-parsed
title: "agy: transcriptRecord 丢弃
  model/input_tokens/cache_read_tokens/output_tokens，tokens 信号恒为 0"
status: ready
labels:
  - gap
  - agy
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on: []
goal_ac: AC-001
---
## Finding
`internal/provider/agy/provider.go:431-440` 的 `transcriptRecord` 只有 step/source/type/status/created_at/content/thinking/tool_calls/error/truncated_fields，没有 `model`、`input_tokens`、`cache_read_tokens`、`output_tokens`；`buildTurns` 只构造 Items/ToolCalls，`Turn.TokenUsage` 与 `Session.Model` 从未赋值。真实 transcript（session `802b30f6-831b-4f2e-be52-637a5453ed65`）的 `PLANNER_RESPONSE` 实测为 `{"model":"gpt-6.1-sol","input_tokens":15200,"cache_read_tokens":0,"output_tokens":34}`，`docs/reference/agy-history-model.md:88` 也记录同样字段。实测 `query_session_signals {type:"tokens", provider:"agy"}` 返回 0 条（Claude 3 条）。注意 `internal/mcp/executor/queries/signals.go:223` 的 jq 过滤器是 Claude 形状（`.type=="assistant" && .message.usage`），对 agy 的 `PLANNER_RESPONSE` 原始记录永不匹配，所以仅赋值 `Turn.TokenUsage` 仍不足以让 tokens 信号返回数据。

## Proposal
解析 `PLANNER_RESPONSE` 的 `model` 与三类 token 到规范模型：`Turn.TokenUsage.{InputTokens,OutputTokens,CacheTokens}`、`Session.Model`（取首个非空 model），并做 session 级累加；同时让 `query_session_signals(type="tokens")` 的投影对 provider 有感知（agy 记录 → 等价的 token 记录，含 provider/session_id/turn/时间戳），或在文档中明确 agy 的 signal 形状并加测试断言。

## Plan
1. 扩展 `transcriptRecord` 字段并解析（缺失/空值为零值，不报错；非数值 fail-closed 并给行号诊断）。
2. 在 `buildTurns` 把 usage 写到所属 Turn；在 `ListSessions/GetSession` 汇总到 Session.TokenUsage，并设置 Session.Model。
3. 让 `HandleQueryTokenUsage` 按 provider 选择投影：Claude 保持现状；agy 从规范化 Turn/Item 投影 token 记录。
4. 增加 fixture 与单测：解析、聚合、信号返回、缺失字段、损坏值；更新 `docs/reference/agy-history-model.md` 与工具描述。

## Acceptance Criteria
- [x] agy `PLANNER_RESPONSE` 的 model/input_tokens/cache_read_tokens/output_tokens 被解析进 `Turn.TokenUsage` 与 `Session.Model`。
- [x] `query_session_signals {type:"tokens", provider:"agy"}` 对 session `802b30f6-…` 返回非空，字段可核对（至少 input=15200、output=34、model=gpt-6.1-sol）。
- [x] 缺失 usage 字段时得到零值且不报错；非数值/损坏记录 fail-closed 且诊断带行号。
- [x] 测试覆盖解析、聚合、信号；文档与工具描述同步。

## Definition of Done
- [x] 真实 agy transcript 的 token 数据可经 MCP 查询，不再被静默丢弃。
- [x] 测试在干净 checkout 可重复；无 provider 回归。

## Evidence
- AC1: `TestLoadTurnsParsesModelAndTokenUsage`, `TestFixtureSessionBasicCarriesTokenUsage`（per-turn 求和、cache_read_tokens→CacheTokens、Session.Model + session 级累加）。
- AC2: 真实 store 上以 temp 构建的 MCP binary 走 stdio 实测：`session_id=802b30f6-831b-4f2e-be52-637a5453ed65` 返回 1 条 `{provider:"agy", type:"assistant", message.model:"gpt-6.1-sol", message.usage:{input_tokens:15200, output_tokens:34, cache_tokens:0}}`；project-scoped 查询返回 22 条 agy token 记录且包含该 session。
- AC3: `TestLoadTurnsMissingUsageIsZero`、`TestLoadTurnsNonNumericTokenFailsClosed`、`TestAgyTokenSignalCorruptFailsClosed`（line 2 / input_tokens 诊断）。
- AC4: `TestNormalizeEmitsTokenSignalShape` + `TestAgyTokenSignalE2E`（真实 handler 路径）；`docs/reference/agy-history-model.md`、`tests/fixtures/agy/README.md`、`conversation-schema.json` 与 tokens 工具描述同步。
- Scoped tests: `go test ./internal/provider/agy/... ./internal/provider/records/... ./internal/provider/rawfiles/... ./internal/mcp/executor/... ./internal/mcp/tools/...` 全绿。

## Dark-axis reading (ADR-007)
- L_G agy-tokens: records=22 session_records=1 input_tokens=15200 output_tokens=34

## Touches
- tasks/gap-agy-token-usage-and-model-never-parsed.md
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/mcp/executor/queries/signals.go
- internal/mcp/executor/querysessions/entry.go
- internal/mcp/executor/agy_token_signal_e2e_test.go
- internal/mcp/tools/tooldefs_query.go
- docs/reference/agy-history-model.md
- tests/fixtures/agy/session-basic.jsonl
- tests/fixtures/agy/conversation-schema.json
- tests/fixtures/agy/README.md